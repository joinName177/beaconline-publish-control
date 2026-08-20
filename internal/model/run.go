package model

import (
	"strings"
	"time"
)

type RunState string

const (
	RunDraft     RunState = "draft"
	RunReview    RunState = "review"
	RunApproved  RunState = "approved"
	RunPublished RunState = "published"
	RunCanceled  RunState = "canceled"
)

type PublicationRun struct {
	ID           string
	ContentID    string
	AudienceID   string
	RequestedBy  string
	ApprovedBy   string
	State        RunState
	Priority     int
	Revision     int64
	ScheduledFor time.Time
	PublishedAt  time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (r PublicationRun) Validate() error {
	if strings.TrimSpace(r.ID) == "" || strings.TrimSpace(r.ContentID) == "" || strings.TrimSpace(r.AudienceID) == "" || strings.TrimSpace(r.RequestedBy) == "" {
		return ErrInvalidInput
	}
	if r.Priority < 1 || r.Priority > 5 {
		return ErrInvalidInput
	}
	return nil
}

func (r PublicationRun) CanTransition(next RunState) bool {
	switch r.State {
	case RunDraft:
		return next == RunReview || next == RunCanceled
	case RunReview:
		return next == RunApproved || next == RunCanceled
	case RunApproved:
		return next == RunPublished || next == RunCanceled
	default:
		return false
	}
}
