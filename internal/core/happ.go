package core

import (
	"crypto/rsa"
	"crypto/x509"
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/crypto/chacha20poly1305"
)

// Happ ships encrypted deep links (happ://crypt … happ://crypt5). The scheme is
// reproducible offline: RSA PKCS#1 v1.5 for crypt…crypt4, and a CDAB permutation
// plus ChaCha20-Poly1305 for crypt5. Keys below are the ones bundled with the client.
//
//go:embed happkeys/pkcs1.json happkeys/crypt5.json
var happKeysFS embed.FS

var (
	happOnce    sync.Once
	happPKCS1   []*rsa.PrivateKey
	happCrypt5  map[string]*rsa.PrivateKey
	happKeyErr  error
)

// IsHappLink reports whether the string looks like an encrypted Happ link.
func IsHappLink(s string) bool {
	s = strings.TrimSpace(s)
	return strings.HasPrefix(s, "happ://crypt")
}

// DecryptHappLink decrypts a happ:// link and returns the plaintext (usually a subscription URL).
func DecryptHappLink(link string) (string, error) {
	path := strings.TrimPrefix(strings.TrimSpace(link), "happ://")
	switch {
	case strings.HasPrefix(path, "crypt5/"):
		return decryptHappCrypt5(strings.TrimPrefix(path, "crypt5/"))
	case strings.HasPrefix(path, "crypt4/"):
		return decryptHappCrypt1to4(3, strings.TrimPrefix(path, "crypt4/"))
	case strings.HasPrefix(path, "crypt3/"):
		return decryptHappCrypt1to4(2, strings.TrimPrefix(path, "crypt3/"))
	case strings.HasPrefix(path, "crypt2/"):
		return decryptHappCrypt1to4(1, strings.TrimPrefix(path, "crypt2/"))
	case strings.HasPrefix(path, "crypt/"):
		return decryptHappCrypt1to4(0, strings.TrimPrefix(path, "crypt/"))
	default:
		return "", fmt.Errorf("неизвестный формат happ-ссылки")
	}
}

func loadHappKeys() error {
	happOnce.Do(func() {
		pkcs1Raw, err := happKeysFS.ReadFile("happkeys/pkcs1.json")
		if err != nil {
			happKeyErr = err
			return
		}
		var list []string
		if err := json.Unmarshal(pkcs1Raw, &list); err != nil {
			happKeyErr = err
			return
		}
		keys := make([]*rsa.PrivateKey, 0, len(list))
		for _, b64 := range list {
			der, err := base64.StdEncoding.DecodeString(b64)
			if err != nil {
				happKeyErr = err
				return
			}
			k, err := x509.ParsePKCS1PrivateKey(der)
			if err != nil {
				happKeyErr = err
				return
			}
			keys = append(keys, k)
		}
		happPKCS1 = keys

		crypt5Raw, err := happKeysFS.ReadFile("happkeys/crypt5.json")
		if err != nil {
			happKeyErr = err
			return
		}
		var byMarker map[string]string
		if err := json.Unmarshal(crypt5Raw, &byMarker); err != nil {
			happKeyErr = err
			return
		}
		m := make(map[string]*rsa.PrivateKey, len(byMarker))
		for marker, b64 := range byMarker {
			der, err := base64.StdEncoding.DecodeString(b64)
			if err != nil {
				happKeyErr = err
				return
			}
			parsed, err := x509.ParsePKCS8PrivateKey(der)
			if err != nil {
				happKeyErr = err
				return
			}
			k, ok := parsed.(*rsa.PrivateKey)
			if !ok {
				happKeyErr = fmt.Errorf("crypt5 key %q is not RSA", marker)
				return
			}
			m[marker] = k
		}
		happCrypt5 = m
	})
	return happKeyErr
}

func decryptHappCrypt1to4(ordinal int, payload string) (string, error) {
	if err := loadHappKeys(); err != nil {
		return "", err
	}
	if ordinal < 0 || ordinal >= len(happPKCS1) {
		return "", fmt.Errorf("нет ключа для crypt%d", ordinal+1)
	}
	key := happPKCS1[ordinal]
	cipherText, err := b64URLDecode(payload)
	if err != nil {
		return "", fmt.Errorf("base64: %w", err)
	}

	var plain []byte
	size := key.Size()
	for i := 0; i < len(cipherText); i += size {
		end := i + size
		if end > len(cipherText) {
			end = len(cipherText)
		}
		chunk, err := rsa.DecryptPKCS1v15(nil, key, cipherText[i:end])
		if err != nil {
			return "", fmt.Errorf("rsa: %w", err)
		}
		plain = append(plain, chunk...)
	}
	return string(plain), nil
}

func decryptHappCrypt5(payload string) (string, error) {
	if err := loadHappKeys(); err != nil {
		return "", err
	}

	shuffled := blockPairSwap([]byte(payload))
	if len(shuffled) < 8 {
		return "", fmt.Errorf("crypt5: слишком короткая ссылка")
	}
	n := len(shuffled)
	marker := string(shuffled[0:4]) + string(shuffled[n-4:n])
	body := shuffled[4 : n-4]
	if len(body) < 13 {
		return "", fmt.Errorf("crypt5: тело слишком короткое")
	}

	nonce := body[0:12]
	rest := body[12:]

	digitLen := 0
	for digitLen < len(rest) && rest[digitLen] >= '0' && rest[digitLen] <= '9' {
		digitLen++
	}
	if digitLen == 0 {
		return "", fmt.Errorf("crypt5: нет длины сегмента")
	}
	segmentLen, err := strconv.Atoi(string(rest[:digitLen]))
	if err != nil {
		return "", fmt.Errorf("crypt5: длина сегмента")
	}
	packed := rest[digitLen:]
	if len(packed) < 1+segmentLen {
		return "", fmt.Errorf("crypt5: сегмент обрезан")
	}
	urlPart := string(packed[1 : 1+segmentLen])
	encPart := string(packed[1+segmentLen:])

	key, ok := happCrypt5[marker]
	if !ok {
		return "", fmt.Errorf("crypt5: неизвестный маркер ключа")
	}

	rsaCipher, err := b64URLDecode(encPart)
	if err != nil {
		return "", fmt.Errorf("crypt5 base64: %w", err)
	}
	rsaPlain, err := rsa.DecryptPKCS1v15(nil, key, rsaCipher)
	if err != nil {
		return "", fmt.Errorf("crypt5 rsa: %w", err)
	}

	chachaKey, err := b64URLDecode(string(swapPairs(rsaPlain)))
	if err != nil {
		return "", fmt.Errorf("crypt5 key: %w", err)
	}
	if len(chachaKey) != chacha20poly1305.KeySize {
		return "", fmt.Errorf("crypt5: ключ %d байт вместо 32", len(chachaKey))
	}

	aead, err := chacha20poly1305.New(chachaKey)
	if err != nil {
		return "", err
	}
	cipherText, err := b64URLDecode(urlPart)
	if err != nil {
		return "", fmt.Errorf("crypt5 payload: %w", err)
	}
	intermediate, err := aead.Open(nil, nonce, cipherText, nil)
	if err != nil {
		return "", fmt.Errorf("crypt5: расшифровка не прошла проверку")
	}

	final, err := b64URLDecode(string(swapPairs(intermediate)))
	if err != nil {
		return "", fmt.Errorf("crypt5 final: %w", err)
	}
	return string(final), nil
}

// swapPairs swaps adjacent bytes: ABCD → BADC.
func swapPairs(b []byte) []byte {
	out := append([]byte(nil), b...)
	for i := 0; i+1 < len(out); i += 2 {
		out[i], out[i+1] = out[i+1], out[i]
	}
	return out
}

// blockPairSwap permutes whole 4-byte blocks: ABCD → CDAB.
func blockPairSwap(b []byte) []byte {
	full := len(b) - len(b)%4
	out := make([]byte, 0, len(b))
	for i := 0; i < full; i += 4 {
		out = append(out, b[i+2], b[i+3], b[i], b[i+1])
	}
	out = append(out, b[full:]...)
	return out
}

// b64URLDecode is lenient: accepts url-safe alphabet, missing padding, stray bits.
func b64URLDecode(s string) ([]byte, error) {
	t := strings.NewReplacer("-", "+", "_", "/", "\n", "", "\r", "", " ", "").Replace(s)
	for len(t)%4 != 0 {
		t += "="
	}
	if b, err := base64.StdEncoding.DecodeString(t); err == nil {
		return b, nil
	}
	return base64.RawStdEncoding.DecodeString(strings.TrimRight(t, "="))
}
