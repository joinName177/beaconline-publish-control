package service

import (
	"context"
	"strings"

	"github.com/joinName177/beaconline-publish-control/internal/model"
)

type CreateAudienceInput struct {
	Name   string
	Region string
	Tags   []string
	Actor  string
}

func (s *Service) CreateAudience(ctx context.Context, input CreateAudienceInput) (model.Audience, error) {
	now := s.timestamp()
	audience := model.Audience{
		ID: model.NewID("aud"), Name: strings.TrimSpace(input.Name),
		Region: strings.TrimSpace(input.Region), Tags: normalizeTags(input.Tags), CreatedAt: now,
	}
	if err := audience.Validate(); err != nil {
		return model.Audience{}, err
	}
	if err := s.repository.CreateAudience(ctx, audience); err != nil {
		return model.Audience{}, err
	}
	s.event(ctx, "audience.created", audience.ID, input.Actor, audience.Name)
	return audience, nil
}

func (s *Service) ListAudiences(ctx context.Context) ([]model.Audience, error) {
	return s.repository.ListAudiences(ctx)
}

func normalizeTags(tags []string) []string {
	result := make([]string, 0, len(tags))
	seen := make(map[string]bool)
	for _, tag := range tags {
		value := strings.ToLower(strings.TrimSpace(tag))
		if value != "" && !seen[value] {
			seen[value] = true
			result = append(result, value)
		}
	}
	return result
}
