package service

import (
	"context"
	"testing"
	"time"
)

func TestPublishCreatesDeliveryForOnlineDisplay(t *testing.T) {
	service := newTestService(t)
	audience := setupAudience(t, service)
	content := setupContent(t, service)
	display, err := service.RegisterDisplay(context.Background(), RegisterDisplayInput{Name: "Station wall", AudienceID: audience.ID, Actor: "ops"})
	if err != nil {
		t.Fatal(err)
	}
	run, err := service.ScheduleRun(context.Background(), ScheduleRunInput{ContentID: content.ID, AudienceID: audience.ID, RequestedBy: "author", Priority: 2, ScheduledFor: time.Now()})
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
	run, deliveries, err := service.PublishRun(context.Background(), run.ID, run.Revision, "publisher")
	if err != nil {
		t.Fatal(err)
	}
	if run.State != "published" || len(deliveries) != 1 || deliveries[0].DisplayID != display.ID {
		t.Fatalf("run=%#v deliveries=%#v", run, deliveries)
	}
}

func TestPublishRejectsAudienceWithoutOnlineDisplay(t *testing.T) {
	service := newTestService(t)
	audience := setupAudience(t, service)
	content := setupContent(t, service)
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
	if _, _, err := service.PublishRun(context.Background(), run.ID, run.Revision, "publisher"); err == nil {
		t.Fatal("expected unavailable display error")
	}
}
