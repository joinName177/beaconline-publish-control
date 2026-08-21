package service

import (
	"context"

	"github.com/joinName177/beaconline-publish-control/internal/model"
)

func (s *Service) PublishRun(ctx context.Context, runID string, expected int64, actor string) (model.PublicationRun, []model.Delivery, error) {
	run, err := s.repository.GetRun(ctx, runID)
	if err != nil {
		return model.PublicationRun{}, nil, err
	}
	if !run.CanTransition(model.RunPublished) {
		return model.PublicationRun{}, nil, model.ErrInvalidTransition
	}
	displays, err := s.repository.ListDisplaysForAudience(ctx, run.AudienceID)
	if err != nil {
		return model.PublicationRun{}, nil, err
	}
	receivers := make([]model.Display, 0, len(displays))
	for _, display := range displays {
		if display.CanReceive() {
			receivers = append(receivers, display)
		}
	}
	if len(receivers) == 0 {
		return model.PublicationRun{}, nil, model.ErrUnavailable
	}
	now := s.timestamp()
	run.State = model.RunPublished
	run.PublishedAt = now
	run.UpdatedAt = now
	updated, err := s.repository.UpdateRun(ctx, run, expected)
	if err != nil {
		return model.PublicationRun{}, nil, err
	}
	deliveries := make([]model.Delivery, 0, len(receivers))
	for _, display := range receivers {
		delivery := model.Delivery{
			ID: model.NewID("dlv"), RunID: run.ID, DisplayID: display.ID, State: model.DeliveryQueued,
			Attempt: 0, Revision: 1, CreatedAt: now, UpdatedAt: now,
		}
		if err := s.repository.CreateDelivery(ctx, delivery); err != nil {
			return updated, deliveries, err
		}
		deliveries = append(deliveries, delivery)
	}
	s.event(ctx, "run.published", run.ID, actor, run.AudienceID)
	return updated, deliveries, nil
}

func (s *Service) MarkDeliverySent(ctx context.Context, deliveryID string, expected int64, actor string) (model.Delivery, error) {
	delivery, err := s.repository.GetDelivery(ctx, deliveryID)
	if err != nil {
		return model.Delivery{}, err
	}
	if delivery.Terminal() {
		return model.Delivery{}, model.ErrInvalidTransition
	}
	delivery.State = model.DeliverySent
	delivery.Attempt++
	delivery.UpdatedAt = s.timestamp()
	updated, err := s.repository.UpdateDelivery(ctx, delivery, expected)
	if err != nil {
		return model.Delivery{}, err
	}
	s.event(ctx, "delivery.sent", delivery.ID, actor, delivery.DisplayID)
	return updated, nil
}

func (s *Service) AcknowledgeDelivery(ctx context.Context, deliveryID string, expected int64, actor string) (model.Delivery, error) {
	delivery, err := s.repository.GetDelivery(ctx, deliveryID)
	if err != nil {
		return model.Delivery{}, err
	}
	if delivery.State != model.DeliverySent {
		return model.Delivery{}, model.ErrInvalidTransition
	}
	delivery.State = model.DeliveryAccepted
	delivery.DeliveredAt = s.timestamp()
	delivery.UpdatedAt = delivery.DeliveredAt
	updated, err := s.repository.UpdateDelivery(ctx, delivery, expected)
	if err != nil {
		return model.Delivery{}, err
	}
	s.event(ctx, "delivery.accepted", delivery.ID, actor, delivery.DisplayID)
	return updated, nil
}
