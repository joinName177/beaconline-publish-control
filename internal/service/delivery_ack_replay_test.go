package service

import (
	"context"
	"errors"
	"testing"

	"github.com/joinName177/beaconline-publish-control/internal/model"
)

func TestMarkDeliverySentRejectsDuplicateCallback(t *testing.T) {
	service := newTestService(t)
	audience := setupAudience(t, service)
	content := setupContent(t, service)
	if _, err := service.RegisterDisplay(context.Background(), RegisterDisplayInput{Name: "East lobby", AudienceID: audience.ID, Actor: "ops"}); err != nil {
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
	delivery, err := service.MarkDeliverySent(context.Background(), deliveries[0].ID, deliveries[0].Revision, "gateway")
	if err != nil {
		t.Fatal(err)
	}
	if delivery.State != model.DeliverySent || delivery.Attempt != 1 {
		t.Fatalf("first callback delivery = %#v", delivery)
	}
	duplicate, err := service.MarkDeliverySent(context.Background(), delivery.ID, delivery.Revision, "gateway")
	if !errors.Is(err, model.ErrInvalidTransition) {
		t.Fatalf("duplicate callback error = %v, want invalid transition", err)
	}
	if duplicate != (model.Delivery{}) {
		t.Fatalf("duplicate callback returned delivery = %#v", duplicate)
	}
}
