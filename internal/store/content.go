package store

import (
	"context"
	"sort"

	"github.com/joinName177/beaconline-publish-control/internal/model"
)

func (s *JSONStore) CreateContent(_ context.Context, content model.Content) error {
	if err := content.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.data.Content[content.ID]; exists {
		return model.ErrAlreadyExists
	}
	s.data.Content[content.ID] = content
	return s.persistLocked()
}

func (s *JSONStore) GetContent(_ context.Context, id string) (model.Content, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	content, ok := s.data.Content[id]
	if !ok {
		return model.Content{}, model.ErrNotFound
	}
	return content, nil
}

func (s *JSONStore) ListContent(_ context.Context) ([]model.Content, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]model.Content, 0, len(s.data.Content))
	for _, content := range s.data.Content {
		items = append(items, content)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].UpdatedAt.After(items[j].UpdatedAt) })
	return items, nil
}

func (s *JSONStore) UpdateContent(_ context.Context, content model.Content, expected int64) (model.Content, error) {
	if err := content.Validate(); err != nil {
		return model.Content{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, exists := s.data.Content[content.ID]
	if !exists {
		return model.Content{}, model.ErrNotFound
	}
	if current.Revision != expected {
		return model.Content{}, model.ErrStaleRevision
	}
	content.Revision = current.Revision + 1
	s.data.Content[content.ID] = content
	if err := s.persistLocked(); err != nil {
		return model.Content{}, err
	}
	return content, nil
}
