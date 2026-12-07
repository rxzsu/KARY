package assets

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
)

// CoreVersion is the sing-box release bundled into the binary. The release
// workflows override it with -X github.com/nsvl/kary/internal/assets.CoreVersion.
var CoreVersion = "1.14.8"

//go:embed bin/sing-box.exe
var coreFS embed.FS

//go:embed bin/dbip-country-lite.mmdb
var geoipFS embed.FS

// GeoIPBytes returns the embedded DB-IP Country Lite mmdb bytes.
func GeoIPBytes() ([]byte, error) {
	return geoipFS.ReadFile("bin/dbip-country-lite.mmdb")
}

// ExtractCore unpacks the embedded sing-box binary into dir and returns its path.
// Re-extraction happens only when the embedded build differs from what is on disk.
func ExtractCore(dir string) (string, error) {
	data, err := coreFS.ReadFile("bin/sing-box.exe")
	if err != nil {
		return "", fmt.Errorf("read embedded core: %w", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}

	path := filepath.Join(dir, "sing-box.exe")
	sum := sha256.Sum256(data)
	stamp := hex.EncodeToString(sum[:12])
	stampPath := path + ".sum"

	if b, err := os.ReadFile(stampPath); err == nil && string(b) == stamp {
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}
	}

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o755); err != nil {
		return "", fmt.Errorf("write core: %w", err)
	}
	// A running sing-box.exe cannot be replaced on Windows; keep the old one then.
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		if _, statErr := os.Stat(path); statErr == nil {
			return path, nil
		}
		return "", fmt.Errorf("install core: %w", err)
	}
	_ = os.WriteFile(stampPath, []byte(stamp), 0o644)
	return path, nil
}
