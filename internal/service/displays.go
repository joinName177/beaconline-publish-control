package service

import (
	"context"
	"strings"

	"github.com/joinName177/beaconline-publish-control/internal/model"
)

type RegisterDisplayInput struct {
	Name       string
	AudienceID string
	Actor      string
}

func (s *Service) RegisterDisplay(ctx context.Context, input RegisterDisplayInput) (model.Display, error) {
	now := s.timestamp()
	display := model.Display{
		ID: model.NewID("dsp"), Name: strings.TrimSpace(input.Name), AudienceID: strings.TrimSpace(input.AudienceID),
		State: model.DisplayOnline, LastSeenAt: now, Revision: 1, CreatedAt: now,
	}
	if err := s.repository.CreateDisplay(ctx, display); err != nil {
		return model.Display{}, err
	}
	s.event(ctx, "display.registered", display.ID, input.Actor, display.Name)
	return display, nil
}

func (s *Service) Heartbeat(ctx context.Context, id string, expected int64, actor string) (model.Display, error) {
	display, err := s.repository.GetDisplay(ctx, id)
	if err != nil {
		return model.Display{}, err
	}
	display.LastSeenAt = s.timestamp()
	if display.State != model.DisplayPaused {
		display.State = model.DisplayOnline
	}
	updated, err := s.repository.UpdateDisplay(ctx, display, expected)
	if err != nil {
		return model.Display{}, err
	}
	s.event(ctx, "display.heartbeat", id, actor, string(display.State))
	return updated, nil
}

func (s *Service) PauseDisplay(ctx context.Context, id string, expected int64, actor string) (model.Display, error) {
	display, err := s.repository.GetDisplay(ctx, id)
	if err != nil {
		return model.Display{}, err
	}
	display.State = model.DisplayPaused
	updated, err := s.repository.UpdateDisplay(ctx, display, expected)
	if err != nil {
		return model.Display{}, err
	}
	s.event(ctx, "display.paused", id, actor, display.Name)
	return updated, nil
}
