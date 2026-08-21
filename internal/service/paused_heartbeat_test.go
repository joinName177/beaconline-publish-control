package service

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/joinName177/beaconline-publish-control/internal/model"
	"github.com/joinName177/beaconline-publish-control/internal/store"
)

func TestHeartbeatKeepsPausedDisplayOutOfPublication(t *testing.T) {
	current := time.Date(2026, 8, 21, 9, 0, 0, 0, time.UTC)
	clock := func() time.Time {
		current = current.Add(time.Minute)
		return current
	}
	repository, err := store.Open(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	service := New(repository, clock)
	audience := setupAudience(t, service)
	content := setupContent(t, service)
	display, err := service.RegisterDisplay(context.Background(), RegisterDisplayInput{Name: "Platform hall", AudienceID: audience.ID, Actor: "ops"})
	if err != nil {
		t.Fatal(err)
	}
	paused, err := service.PauseDisplay(context.Background(), display.ID, display.Revision, "operator")
	if err != nil {
		t.Fatal(err)
	}
	if paused.State != model.DisplayPaused {
		t.Fatalf("paused display state = %s", paused.State)
	}
	updated, err := service.Heartbeat(context.Background(), paused.ID, paused.Revision, "gateway")
	if err != nil {
		t.Fatal(err)
	}
	if updated.State != model.DisplayPaused {
		t.Fatalf("heartbeat resumed manually paused display: state = %s, want paused", updated.State)
	}
	if !updated.LastSeenAt.After(paused.LastSeenAt) {
		t.Fatalf("heartbeat last seen = %s, paused last seen = %s", updated.LastSeenAt, paused.LastSeenAt)
	}

	run, err := service.ScheduleRun(context.Background(), ScheduleRunInput{ContentID: content.ID, AudienceID: audience.ID, RequestedBy: "author", Priority: 2})
	if err != nil {
		t.Fatal(err)
	}
	run, err = service.SubmitRun(context.Background(), run.ID, run.Revision, "author")
	if err != nil {
		t.Fatal(err)
	}
	run, err = service.ApproveRun(context.Background(), run.ID, run.Revision, "reviewer")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := service.PublishRun(context.Background(), run.ID, run.Revision, "publisher"); !errors.Is(err, model.ErrUnavailable) {
		t.Fatalf("publish error with only paused display = %v, want unavailable", err)
	}
	deliveries, err := service.Deliveries(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(deliveries) != 0 {
		t.Fatalf("deliveries for paused display = %d, want 0", len(deliveries))
	}
}
