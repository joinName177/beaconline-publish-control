package service

import (
	"context"

	"github.com/joinName177/beaconline-publish-control/internal/model"
)

func (s *Service) event(ctx context.Context, topic, entityID, actor, detail string) {
	_ = s.repository.AppendEvent(ctx, model.Event{
		ID: model.NewID("evt"), Topic: topic, EntityID: entityID, Actor: actor, Detail: detail, CreatedAt: s.timestamp(),
	})
}

func (s *Service) Events(ctx context.Context, entityID string) ([]model.Event, error) {
	return s.repository.ListEvents(ctx, entityID)
}
