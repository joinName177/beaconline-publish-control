package service

import (
	"context"
	"errors"
	"testing"

	"github.com/joinName177/beaconline-publish-control/internal/model"
)

func TestRetryStopsAfterThreeFailedAttempts(t *testing.T) {
	service := newTestService(t)
	audience := setupAudience(t, service)
	content := setupContent(t, service)
	if _, err := service.RegisterDisplay(context.Background(), RegisterDisplayInput{Name: "North gate", AudienceID: audience.ID, Actor: "ops"}); err != nil {
		t.Fatal(err)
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
	_, deliveries, err := service.PublishRun(context.Background(), run.ID, run.Revision, "publisher")
	if err != nil {
		t.Fatal(err)
	}
	delivery := deliveries[0]
	for failure := 1; failure <= 3; failure++ {
		delivery, err = service.FailDelivery(context.Background(), delivery.ID, delivery.Revision, "display timeout", "gateway")
		if err != nil {
			t.Fatal(err)
		}
		if delivery.Attempt != failure {
			t.Fatalf("failure %d recorded attempt %d, want %d", failure, delivery.Attempt, failure)
		}
		if failure < 3 {
			delivery, err = service.RetryDelivery(context.Background(), delivery.ID, delivery.Revision, "operator")
			if err != nil {
				t.Fatal(err)
			}
			if delivery.State != model.DeliveryQueued {
				t.Fatalf("delivery state after retry = %s, want queued", delivery.State)
			}
		}
	}
	if _, err := service.RetryDelivery(context.Background(), delivery.ID, delivery.Revision, "operator"); !errors.Is(err, model.ErrInvalidTransition) {
		t.Fatalf("fourth retry error = %v, want invalid transition", err)
	}
}
