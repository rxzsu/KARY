//go:build windows

package core

import (
	"os"
	"strings"
	"testing"
)

func TestDPAPIRoundTrip(t *testing.T) {
	const plain = "AGE-SECRET-KEY-1TESTKEY"
	enc, err := protectSecret(plain)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(enc, dpapiPrefix) {
		t.Fatalf("encrypted value has no prefix: %q", enc)
	}
	if enc == plain {
		t.Fatal("value was not encrypted")
	}
	dec, err := unprotectSecret(enc)
	if err != nil {
		t.Fatal(err)
	}
	if dec != plain {
		t.Fatalf("decrypted = %q, want %q", dec, plain)
	}
}

func TestStoreEncryptsAgeKeyAtRest(t *testing.T) {
	const key = "AGE-SECRET-KEY-1SECRETVALUE"
	dir := t.TempDir()
	store := NewStore(dir)

	if err := store.SaveProfiles([]Profile{{ID: "p", Name: "p", AgeKey: key}}); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(store.Path("profiles.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), key) {
		t.Fatal("age key written in plaintext")
	}
	if !strings.Contains(string(raw), dpapiPrefix) {
		t.Fatal("no dpapi marker in profiles.json")
	}

	loaded, err := store.LoadProfiles()
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) != 1 || loaded[0].AgeKey != key {
		t.Fatalf("loaded profiles = %+v", loaded)
	}
}
