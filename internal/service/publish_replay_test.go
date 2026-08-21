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

func TestPublishRejectsStaleReplayWithoutDuplicateDeliveries(t *testing.T) {
	repository, err := store.Open(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	service := New(repository, time.Now)
	audience := setupAudience(t, service)
	content := setupContent(t, service)
	display, err := service.RegisterDisplay(context.Background(), RegisterDisplayInput{Name: "Lobby wall", AudienceID: audience.ID, Actor: "ops"})
	if err != nil {
		t.Fatal(err)
	}
	run, err := service.ScheduleRun(context.Background(), ScheduleRunInput{
		ContentID: content.ID, AudienceID: audience.ID, RequestedBy: "author", Priority: 2, ScheduledFor: time.Now(),
	})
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

	_, _, err = service.PublishRun(context.Background(), run.ID, run.Revision-1, "publisher")
	if !errors.Is(err, model.ErrStaleRevision) {
		t.Fatalf("stale publish error = %v, want stale revision", err)
	}
	deliveries, err := repository.ListDeliveriesForRun(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(deliveries) != 0 {
		t.Fatalf("deliveries after stale publish = %d, want 0", len(deliveries))
	}

	first := model.Delivery{
		ID: "dlv-replay-first", RunID: run.ID, DisplayID: display.ID, State: model.DeliveryQueued,
		Attempt: 0, Revision: 1, CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	if err := repository.CreateDelivery(context.Background(), first); err != nil {
		t.Fatal(err)
	}
	duplicate := first
	duplicate.ID = "dlv-replay-second"
	if err := repository.CreateDelivery(context.Background(), duplicate); !errors.Is(err, model.ErrAlreadyExists) {
		t.Fatalf("duplicate delivery error = %v, want already exists", err)
	}
}
