package core

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/metacubex/age"
	"github.com/metacubex/age/armor"
)

const (
	ageArmorHeader       = "-----BEGIN AGE ENCRYPTED FILE-----"
	maxAgePlaintextBytes = 16 * 1024 * 1024
)

// ErrAgeKeyRequired means the subscription is age-encrypted and no key was supplied.
var ErrAgeKeyRequired = errors.New("подписка зашифрована age — нужен секретный ключ AGE-SECRET-KEY-1…")

// IsAgeEncrypted reports whether the response body is an ASCII-armored age file.
func IsAgeEncrypted(body []byte) bool {
	return strings.HasPrefix(strings.TrimSpace(string(body)), ageArmorHeader)
}

// DecryptAgeSubscription unwraps an armored age file into the plain subscription body.
func DecryptAgeSubscription(body []byte, secretKey string) ([]byte, error) {
	text := strings.TrimSpace(string(body))
	if !strings.HasPrefix(text, ageArmorHeader) {
		return body, nil
	}
	secretKey = strings.TrimSpace(secretKey)
	if secretKey == "" {
		return nil, ErrAgeKeyRequired
	}

	identity, err := parseAgeIdentity(secretKey)
	if err != nil {
		return nil, err
	}

	reader, err := age.Decrypt(armor.NewReader(strings.NewReader(text)), identity)
	if err != nil {
		var noMatch *age.NoIdentityMatchError
		if errors.As(err, &noMatch) {
			return nil, fmt.Errorf("age: ключ не подходит к этой подписке")
		}
		return nil, fmt.Errorf("age: повреждённый файл (%v)", err)
	}

	plain, err := io.ReadAll(io.LimitReader(reader, maxAgePlaintextBytes+1))
	if err != nil {
		return nil, fmt.Errorf("age: чтение (%v)", err)
	}
	if len(plain) > maxAgePlaintextBytes {
		return nil, fmt.Errorf("age: распакованная подписка больше 16 МБ")
	}
	if len(bytes.TrimSpace(plain)) == 0 {
		return nil, fmt.Errorf("age: пустой результат")
	}
	return plain, nil
}

func parseAgeIdentity(secretKey string) (age.Identity, error) {
	if strings.ContainsAny(secretKey, "\r\n") {
		return nil, fmt.Errorf("age: ключ должен быть одной строкой")
	}
	switch {
	case strings.HasPrefix(secretKey, "AGE-SECRET-KEY-1"):
		id, err := age.ParseX25519Identity(secretKey)
		if err != nil {
			return nil, fmt.Errorf("age: неверный X25519-ключ")
		}
		return id, nil
	case strings.HasPrefix(secretKey, "AGE-SECRET-KEY-PQ-1"):
		id, err := age.ParseHybridIdentity(secretKey)
		if err != nil {
			return nil, fmt.Errorf("age: неверный гибридный ключ")
		}
		return id, nil
	default:
		return nil, fmt.Errorf("age: ожидается ключ AGE-SECRET-KEY-1… или AGE-SECRET-KEY-PQ-1…")
	}
}
