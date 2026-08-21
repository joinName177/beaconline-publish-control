package store

import (
	"context"
	"sort"

	"github.com/joinName177/beaconline-publish-control/internal/model"
)

func (s *JSONStore) CreateDelivery(_ context.Context, delivery model.Delivery) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.data.Deliveries[delivery.ID]; exists {
		return model.ErrAlreadyExists
	}
	if _, exists := s.data.Runs[delivery.RunID]; !exists {
		return model.ErrNotFound
	}
	if _, exists := s.data.Displays[delivery.DisplayID]; !exists {
		return model.ErrNotFound
	}
	for _, existing := range s.data.Deliveries {
		if existing.RunID == delivery.RunID && existing.DisplayID == delivery.DisplayID {
			return model.ErrAlreadyExists
		}
	}
	s.data.Deliveries[delivery.ID] = delivery
	return s.persistLocked()
}

func (s *JSONStore) GetDelivery(_ context.Context, id string) (model.Delivery, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	delivery, ok := s.data.Deliveries[id]
	if !ok {
		return model.Delivery{}, model.ErrNotFound
	}
	return delivery, nil
}

func (s *JSONStore) ListDeliveriesForRun(_ context.Context, runID string) ([]model.Delivery, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]model.Delivery, 0)
	for _, delivery := range s.data.Deliveries {
		if delivery.RunID == runID {
			items = append(items, delivery)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.Before(items[j].CreatedAt) })
	return items, nil
}

func (s *JSONStore) UpdateDelivery(_ context.Context, delivery model.Delivery, expected int64) (model.Delivery, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, exists := s.data.Deliveries[delivery.ID]
	if !exists {
		return model.Delivery{}, model.ErrNotFound
	}
	if current.Revision != expected {
		return model.Delivery{}, model.ErrStaleRevision
	}
	delivery.Revision = current.Revision + 1
	s.data.Deliveries[delivery.ID] = delivery
	if err := s.persistLocked(); err != nil {
		return model.Delivery{}, err
	}
	return delivery, nil
}
