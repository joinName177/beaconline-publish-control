package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"github.com/joinName177/beaconline-publish-control/internal/model"
)

type JSONStore struct {
	path string
	mu   sync.RWMutex
	data state
}

func Open(path string) (*JSONStore, error) {
	store := &JSONStore{path: path, data: newState()}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) || len(raw) == 0 {
		return store, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(raw, &store.data); err != nil {
		return nil, err
	}
	store.ensureMaps()
	return store, nil
}

func (s *JSONStore) ensureMaps() {
	if s.data.Audiences == nil {
		s.data.Audiences = make(map[string]model.Audience)
	}
	if s.data.Displays == nil {
		s.data.Displays = make(map[string]model.Display)
	}
	if s.data.Content == nil {
		s.data.Content = make(map[string]model.Content)
	}
	if s.data.Runs == nil {
		s.data.Runs = make(map[string]model.PublicationRun)
	}
	if s.data.Deliveries == nil {
		s.data.Deliveries = make(map[string]model.Delivery)
	}
	if s.data.Events == nil {
		s.data.Events = make([]model.Event, 0)
	}
}

func (s *JSONStore) persistLocked() error {
	raw, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	temporary := s.path + ".tmp"
	if err := os.WriteFile(temporary, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(temporary, s.path)
}
