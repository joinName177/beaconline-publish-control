package service

import (
	"context"
	"time"

	"github.com/joinName177/beaconline-publish-control/internal/model"
)

type ScheduleRunInput struct {
	ContentID    string
	AudienceID   string
	RequestedBy  string
	Priority     int
	ScheduledFor time.Time
}

func (s *Service) ScheduleRun(ctx context.Context, input ScheduleRunInput) (model.PublicationRun, error) {
	now := s.timestamp()
	if err := validateSchedule(input, now); err != nil {
		return model.PublicationRun{}, err
	}
	content, err := s.repository.GetContent(ctx, input.ContentID)
	if err != nil {
		return model.PublicationRun{}, err
	}
	if content.Archived {
		return model.PublicationRun{}, model.ErrInvalidTransition
	}
	if _, err := s.repository.GetAudience(ctx, input.AudienceID); err != nil {
		return model.PublicationRun{}, err
	}
	run := model.PublicationRun{
		ID: model.NewID("run"), ContentID: input.ContentID, AudienceID: input.AudienceID,
		RequestedBy: normalizeActor(input.RequestedBy), State: model.RunDraft, Priority: input.Priority,
		Revision: 1, ScheduledFor: input.ScheduledFor.UTC(), CreatedAt: now, UpdatedAt: now,
	}
	if err := s.repository.CreateRun(ctx, run); err != nil {
		return model.PublicationRun{}, err
	}
	s.event(ctx, "run.scheduled", run.ID, input.RequestedBy, content.Title)
	return run, nil
}

func (s *Service) SubmitRun(ctx context.Context, runID string, expected int64, actor string) (model.PublicationRun, error) {
	return s.transitionRun(ctx, runID, expected, model.RunReview, actor, "")
}

func (s *Service) ApproveRun(ctx context.Context, runID string, expected int64, actor string) (model.PublicationRun, error) {
	return s.transitionRun(ctx, runID, expected, model.RunApproved, actor, actor)
}

func (s *Service) CancelRun(ctx context.Context, runID string, expected int64, actor string) (model.PublicationRun, error) {
	return s.transitionRun(ctx, runID, expected, model.RunCanceled, actor, "")
}

func (s *Service) transitionRun(ctx context.Context, runID string, expected int64, next model.RunState, actor, approver string) (model.PublicationRun, error) {
	run, err := s.repository.GetRun(ctx, runID)
	if err != nil {
		return model.PublicationRun{}, err
	}
	if !run.CanTransition(next) {
		return model.PublicationRun{}, model.ErrInvalidTransition
	}
	run.State = next
	if approver != "" {
		run.ApprovedBy = approver
	}
	run.UpdatedAt = s.timestamp()
	updated, err := s.repository.UpdateRun(ctx, run, expected)
	if err != nil {
		return model.PublicationRun{}, err
	}
	s.event(ctx, "run."+string(next), run.ID, actor, string(next))
	return updated, nil
}
