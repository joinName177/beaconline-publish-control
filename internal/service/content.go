package service

import (
	"context"
	"strings"

	"github.com/joinName177/beaconline-publish-control/internal/model"
)

type CreateContentInput struct {
	Title string
	Body  string
	Kind  model.ContentKind
	Owner string
}

func (s *Service) CreateContent(ctx context.Context, input CreateContentInput) (model.Content, error) {
	now := s.timestamp()
	content := model.Content{
		ID: model.NewID("cnt"), Title: strings.TrimSpace(input.Title), Body: strings.TrimSpace(input.Body),
		Kind: input.Kind, Owner: strings.TrimSpace(input.Owner), Revision: 1, CreatedAt: now, UpdatedAt: now,
	}
	if err := s.repository.CreateContent(ctx, content); err != nil {
		return model.Content{}, err
	}
	s.event(ctx, "content.created", content.ID, input.Owner, content.Title)
	return content, nil
}

func (s *Service) ReviseContent(ctx context.Context, contentID string, expected int64, title, body, actor string) (model.Content, error) {
	content, err := s.repository.GetContent(ctx, contentID)
	if err != nil {
		return model.Content{}, err
	}
	if content.Archived {
		return model.Content{}, model.ErrInvalidTransition
	}
	content.Title = strings.TrimSpace(title)
	content.Body = strings.TrimSpace(body)
	content.UpdatedAt = s.timestamp()
	updated, err := s.repository.UpdateContent(ctx, content, expected)
	if err != nil {
		return model.Content{}, err
	}
	s.event(ctx, "content.revised", content.ID, actor, content.Summary())
	return updated, nil
}

func (s *Service) ArchiveContent(ctx context.Context, contentID string, expected int64, actor string) (model.Content, error) {
	content, err := s.repository.GetContent(ctx, contentID)
	if err != nil {
		return model.Content{}, err
	}
	content.Archived = true
	content.UpdatedAt = s.timestamp()
	updated, err := s.repository.UpdateContent(ctx, content, expected)
	if err != nil {
		return model.Content{}, err
	}
	s.event(ctx, "content.archived", content.ID, actor, content.Title)
	return updated, nil
}

func (s *Service) ListContent(ctx context.Context) ([]model.Content, error) {
	return s.repository.ListContent(ctx)
}
