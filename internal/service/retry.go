package service

import (
	"context"
	"strings"

	"github.com/joinName177/beaconline-publish-control/internal/model"
)

func (s *Service) FailDelivery(ctx context.Context, deliveryID string, expected int64, message, actor string) (model.Delivery, error) {
	delivery, err := s.repository.GetDelivery(ctx, deliveryID)
	if err != nil {
		return model.Delivery{}, err
	}
	if delivery.Terminal() {
		return model.Delivery{}, model.ErrInvalidTransition
	}
	delivery.State = model.DeliveryFailed
	delivery.Attempt++
	delivery.Message = strings.TrimSpace(message)
	delivery.UpdatedAt = s.timestamp()
	updated, err := s.repository.UpdateDelivery(ctx, delivery, expected)
	if err != nil {
		return model.Delivery{}, err
	}
	s.event(ctx, "delivery.failed", delivery.ID, actor, delivery.Message)
	return updated, nil
}

func (s *Service) RetryDelivery(ctx context.Context, deliveryID string, expected int64, actor string) (model.Delivery, error) {
	delivery, err := s.repository.GetDelivery(ctx, deliveryID)
	if err != nil {
		return model.Delivery{}, err
	}
	if !delivery.Retryable() {
		return model.Delivery{}, model.ErrInvalidTransition
	}
	display, err := s.repository.GetDisplay(ctx, delivery.DisplayID)
	if err != nil {
		return model.Delivery{}, err
	}
	if !display.CanReceive() {
		return model.Delivery{}, model.ErrUnavailable
	}
	delivery.State = model.DeliveryQueued
	delivery.Message = ""
	delivery.UpdatedAt = s.timestamp()
	updated, err := s.repository.UpdateDelivery(ctx, delivery, expected)
	if err != nil {
		return model.Delivery{}, err
	}
	s.event(ctx, "delivery.requeued", delivery.ID, actor, delivery.DisplayID)
	return updated, nil
}

func (s *Service) Deliveries(ctx context.Context, runID string) ([]model.Delivery, error) {
	if _, err := s.repository.GetRun(ctx, runID); err != nil {
		return nil, err
	}
	return s.repository.ListDeliveriesForRun(ctx, runID)
}
