package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestInstallPayloadFileReplacesExistingFile(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "kary.exe")
	if err := os.WriteFile(target, []byte("old-version"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := installPayloadFile(dir, bytes.NewReader([]byte("new-version")), 0); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "new-version" {
		t.Fatalf("target = %q", got)
	}
	if _, err := os.Stat(target + ".previous"); !os.IsNotExist(err) {
		t.Fatalf("backup should be removed, stat err=%v", err)
	}
}

func TestInstallPayloadFileRestoresOldVersionOnReplaceFailure(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "kary.exe")
	oldReplace := replaceFile
	oldCalls := 0
	replaceFile = func(old, new string) error {
		oldCalls++
		if oldCalls == 2 {
			return errors.New("simulated replacement failure")
		}
		return os.Rename(old, new)
	}
	defer func() { replaceFile = oldReplace }()
	if err := os.WriteFile(target, []byte("old-version"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := installPayloadFile(dir, bytes.NewReader([]byte("new-version")), 0)
	if err == nil || !strings.Contains(err.Error(), "восстановлена") {
		t.Fatalf("expected rollback error, got %v", err)
	}
	got, readErr := os.ReadFile(target)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(got) != "old-version" {
		t.Fatalf("old version not restored: %q", got)
	}
	if _, err := os.Stat(target + ".new"); !os.IsNotExist(err) {
		t.Fatalf("temporary file remains, stat err=%v", err)
	}
}

func TestInstallPayloadFileRejectsEmptyPayload(t *testing.T) {
	dir := t.TempDir()
	err := installPayloadFile(dir, bytes.NewReader(nil), 0)
	if err == nil || !strings.Contains(err.Error(), "пуст") {
		t.Fatalf("expected empty payload error, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "kary.exe")); !os.IsNotExist(err) {
		t.Fatalf("target unexpectedly created, err=%v", err)
	}
}

func TestInstallPayloadFileWaitFailurePreservesExistingVersion(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "kary.exe")
	if err := os.WriteFile(target, []byte("old-version"), 0o600); err != nil {
		t.Fatal(err)
	}
	oldWait := waitForProcessFn
	waitForProcessFn = func(int, time.Duration) error { return errors.New("still running") }
	defer func() { waitForProcessFn = oldWait }()
	err := installPayloadFile(dir, bytes.NewReader([]byte("new-version")), 123)
	if err == nil {
		t.Fatal("expected wait failure")
	}
	got, readErr := os.ReadFile(target)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(got) != "old-version" {
		t.Fatalf("existing version changed: %q", got)
	}
}
