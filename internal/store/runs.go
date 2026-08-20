package store

import (
	"context"
	"sort"

	"github.com/joinName177/beaconline-publish-control/internal/model"
)

func (s *JSONStore) CreateRun(_ context.Context, run model.PublicationRun) error {
	if err := run.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.data.Runs[run.ID]; exists {
		return model.ErrAlreadyExists
	}
	if _, exists := s.data.Content[run.ContentID]; !exists {
		return model.ErrNotFound
	}
	if _, exists := s.data.Audiences[run.AudienceID]; !exists {
		return model.ErrNotFound
	}
	s.data.Runs[run.ID] = run
	return s.persistLocked()
}

func (s *JSONStore) GetRun(_ context.Context, id string) (model.PublicationRun, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	run, ok := s.data.Runs[id]
	if !ok {
		return model.PublicationRun{}, model.ErrNotFound
	}
	return run, nil
}

func (s *JSONStore) ListRuns(_ context.Context) ([]model.PublicationRun, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]model.PublicationRun, 0, len(s.data.Runs))
	for _, run := range s.data.Runs {
		items = append(items, run)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].UpdatedAt.After(items[j].UpdatedAt) })
	return items, nil
}

func (s *JSONStore) UpdateRun(_ context.Context, run model.PublicationRun, expected int64) (model.PublicationRun, error) {
	if err := run.Validate(); err != nil {
		return model.PublicationRun{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, exists := s.data.Runs[run.ID]
	if !exists {
		return model.PublicationRun{}, model.ErrNotFound
	}
	if current.Revision != expected {
		return model.PublicationRun{}, model.ErrStaleRevision
	}
	run.Revision = current.Revision + 1
	s.data.Runs[run.ID] = run
	if err := s.persistLocked(); err != nil {
		return model.PublicationRun{}, err
	}
	return run, nil
}
