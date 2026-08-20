package service

import (
	"strings"
	"time"

	"github.com/joinName177/beaconline-publish-control/internal/model"
)

func validateSchedule(input ScheduleRunInput, now time.Time) error {
	if strings.TrimSpace(input.ContentID) == "" || strings.TrimSpace(input.AudienceID) == "" || strings.TrimSpace(input.RequestedBy) == "" {
		return model.ErrInvalidInput
	}
	if input.Priority < 1 || input.Priority > 5 {
		return model.ErrInvalidInput
	}
	if !input.ScheduledFor.IsZero() && input.ScheduledFor.Before(now.Add(-time.Minute)) {
		return model.ErrInvalidInput
	}
	return nil
}

func normalizeActor(actor string) string {
	value := strings.TrimSpace(actor)
	if value == "" {
		return "anonymous"
	}
	return value
}
