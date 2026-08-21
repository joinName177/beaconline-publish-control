package service

import (
	"context"
	"time"

	"github.com/joinName177/beaconline-publish-control/internal/model"
)

type reportRepository interface {
	SummarizeRun(context.Context, string) (model.RunSummary, error)
	SummarizeAudience(context.Context, string) (model.AudienceSummary, error)
	SystemSummary(context.Context, time.Time) (model.SystemSummary, error)
	RecentRuns(context.Context, int) ([]model.PublicationRun, error)
}

func (s *Service) RunSummary(ctx context.Context, runID string) (model.RunSummary, error) {
	repository, ok := s.repository.(reportRepository)
	if !ok {
		return model.RunSummary{}, model.ErrUnavailable
	}
	return repository.SummarizeRun(ctx, runID)
}

func (s *Service) AudienceSummary(ctx context.Context, audienceID string) (model.AudienceSummary, error) {
	repository, ok := s.repository.(reportRepository)
	if !ok {
		return model.AudienceSummary{}, model.ErrUnavailable
	}
	return repository.SummarizeAudience(ctx, audienceID)
}

func (s *Service) SystemSummary(ctx context.Context) (model.SystemSummary, error) {
	repository, ok := s.repository.(reportRepository)
	if !ok {
		return model.SystemSummary{}, model.ErrUnavailable
	}
	return repository.SystemSummary(ctx, s.timestamp())
}

func (s *Service) RecentRuns(ctx context.Context, limit int) ([]model.PublicationRun, error) {
	repository, ok := s.repository.(reportRepository)
	if !ok {
		return nil, model.ErrUnavailable
	}
	if limit > 100 {
		limit = 100
	}
	return repository.RecentRuns(ctx, limit)
}
