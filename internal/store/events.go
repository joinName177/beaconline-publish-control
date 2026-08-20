package store

import (
	"context"
	"sort"

	"github.com/joinName177/beaconline-publish-control/internal/model"
)

func (s *JSONStore) AppendEvent(_ context.Context, event model.Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Events = append(s.data.Events, event)
	return s.persistLocked()
}

func (s *JSONStore) ListEvents(_ context.Context, entityID string) ([]model.Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]model.Event, 0)
	for _, event := range s.data.Events {
		if entityID == "" || event.EntityID == entityID {
			items = append(items, event)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.After(items[j].CreatedAt) })
	return items, nil
}
