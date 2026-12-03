package core

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Store persists settings and profiles as JSON files in the app data directory.
type Store struct {
	dir string
	mu  sync.Mutex
}

func NewStore(dir string) *Store {
	return &Store{dir: dir}
}

func (s *Store) Dir() string { return s.dir }

func (s *Store) ensure() error {
	return os.MkdirAll(s.dir, 0o755)
}

func (s *Store) Path(name string) string { return filepath.Join(s.dir, name) }

func (s *Store) readJSON(name string, dst any) error {
	b, err := os.ReadFile(s.Path(name))
	if err != nil {
		return err
	}
	return json.Unmarshal(b, dst)
}

func (s *Store) writeJSON(name string, v any) error {
	if err := s.ensure(); err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.Path(name) + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.Path(name))
}

// LoadSettings reads settings, falling back to defaults on a fresh install.
func (s *Store) LoadSettings() (Settings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	set := defaultSettings()
	err := s.readJSON("settings.json", &set)
	if errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	if set.MixedPort == 0 {
		set.MixedPort = 2080
	}
	if set.ClashPort == 0 {
		set.ClashPort = 9090
	}
	if set.ClashSecret == "" {
		set.ClashSecret = "kary-local"
	}
	return set, err
}

func (s *Store) SaveSettings(set Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writeJSON("settings.json", set)
}

func (s *Store) LoadProfiles() ([]Profile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var list []Profile
	err := s.readJSON("profiles.json", &list)
	if errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	return list, err
}

func (s *Store) SaveProfiles(list []Profile) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writeJSON("profiles.json", list)
}

// WriteConfig stores the generated sing-box config for the running session.
func (s *Store) WriteConfig(data []byte) (string, error) {
	if err := s.ensure(); err != nil {
		return "", err
	}
	path := s.Path("config.json")
	return path, os.WriteFile(path, data, 0o644)
}

// Touch returns a fresh modification timestamp.
func Touch() int64 { return time.Now().Unix() }
