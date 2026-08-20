package store

import (
	"context"
	"sort"

	"github.com/joinName177/beaconline-publish-control/internal/model"
)

func (s *JSONStore) CreateAudience(_ context.Context, audience model.Audience) error {
	if err := audience.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.data.Audiences[audience.ID]; exists {
		return model.ErrAlreadyExists
	}
	s.data.Audiences[audience.ID] = audience
	return s.persistLocked()
}

func (s *JSONStore) GetAudience(_ context.Context, id string) (model.Audience, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	audience, ok := s.data.Audiences[id]
	if !ok {
		return model.Audience{}, model.ErrNotFound
	}
	audience.Tags = append([]string(nil), audience.Tags...)
	return audience, nil
}

func (s *JSONStore) ListAudiences(_ context.Context) ([]model.Audience, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]model.Audience, 0, len(s.data.Audiences))
	for _, audience := range s.data.Audiences {
		audience.Tags = append([]string(nil), audience.Tags...)
		items = append(items, audience)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return items, nil
}
