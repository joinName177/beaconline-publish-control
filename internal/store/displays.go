package store

import (
	"context"
	"sort"

	"github.com/joinName177/beaconline-publish-control/internal/model"
)

func (s *JSONStore) CreateDisplay(_ context.Context, display model.Display) error {
	if err := display.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.data.Displays[display.ID]; exists {
		return model.ErrAlreadyExists
	}
	if _, exists := s.data.Audiences[display.AudienceID]; !exists {
		return model.ErrNotFound
	}
	s.data.Displays[display.ID] = display
	return s.persistLocked()
}

func (s *JSONStore) GetDisplay(_ context.Context, id string) (model.Display, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	display, ok := s.data.Displays[id]
	if !ok {
		return model.Display{}, model.ErrNotFound
	}
	return display, nil
}

func (s *JSONStore) ListDisplaysForAudience(_ context.Context, audienceID string) ([]model.Display, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]model.Display, 0)
	for _, display := range s.data.Displays {
		if display.AudienceID == audienceID {
			items = append(items, display)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return items, nil
}

func (s *JSONStore) UpdateDisplay(_ context.Context, display model.Display, expected int64) (model.Display, error) {
	if err := display.Validate(); err != nil {
		return model.Display{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, exists := s.data.Displays[display.ID]
	if !exists {
		return model.Display{}, model.ErrNotFound
	}
	if current.Revision != expected {
		return model.Display{}, model.ErrStaleRevision
	}
	display.Revision = current.Revision + 1
	s.data.Displays[display.ID] = display
	if err := s.persistLocked(); err != nil {
		return model.Display{}, err
	}
	return display, nil
}
