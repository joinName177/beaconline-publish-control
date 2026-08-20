package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/joinName177/beaconline-publish-control/internal/model"
	"github.com/joinName177/beaconline-publish-control/internal/store"
)

type cancelAfterFirstDeliveryStore struct {
	store.Repository
	cancel context.CancelFunc
	once   sync.Once
}

func (s *cancelAfterFirstDeliveryStore) CreateDelivery(ctx context.Context, delivery model.Delivery) error {
	if err := s.Repository.CreateDelivery(ctx, delivery); err != nil {
		return err
	}
	s.once.Do(s.cancel)
	return nil
}

func TestPublishStopsCreatingDeliveriesWhenRequestIsCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	repository, err := store.Open(t.TempDir() + "/state.json")
	if err != nil {
		t.Fatal(err)
	}
	service := New(&cancelAfterFirstDeliveryStore{Repository: repository, cancel: cancel}, time.Now)
	audience := setupAudience(t, service)
	content := setupContent(t, service)
	for _, name := range []string{"Concourse", "Platform"} {
		if _, err := service.RegisterDisplay(ctx, RegisterDisplayInput{Name: name, AudienceID: audience.ID, Actor: "ops"}); err != nil {
			t.Fatal(err)
		}
	}
	run, err := service.ScheduleRun(ctx, ScheduleRunInput{
		ContentID: content.ID, AudienceID: audience.ID, RequestedBy: "ops", Priority: 3, ScheduledFor: time.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	run, err = service.SubmitRun(ctx, run.ID, run.Revision, "ops")
	if err != nil {
		t.Fatal(err)
	}
	run, err = service.ApproveRun(ctx, run.ID, run.Revision, "reviewer")
	if err != nil {
		t.Fatal(err)
	}

	_, _, err = service.PublishRun(ctx, run.ID, run.Revision, "publisher")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("publish error = %v, want context canceled", err)
	}
	deliveries, err := repository.ListDeliveriesForRun(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(deliveries) != 1 {
		t.Fatalf("deliveries = %d, want only the first accepted write", len(deliveries))
	}
	current, err := repository.GetRun(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if current.State != model.RunApproved {
		t.Fatalf("run state = %s, want approved after cancellation", current.State)
	}
}
