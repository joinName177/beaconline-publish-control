package service

import (
	"context"
	"testing"
	"time"

	"github.com/joinName177/beaconline-publish-control/internal/model"
)

func TestRunMovesThroughApproval(t *testing.T) {
	service := newTestService(t)
	audience := setupAudience(t, service)
	content := setupContent(t, service)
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
	if run.State != model.RunApproved || run.ApprovedBy != "reviewer" {
		t.Fatalf("run = %#v", run)
	}
}

func TestRunRejectsInvalidTransition(t *testing.T) {
	service := newTestService(t)
	audience := setupAudience(t, service)
	content := setupContent(t, service)
	run, err := service.ScheduleRun(context.Background(), ScheduleRunInput{ContentID: content.ID, AudienceID: audience.ID, RequestedBy: "author", Priority: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.ApproveRun(context.Background(), run.ID, run.Revision, "reviewer"); err != model.ErrInvalidTransition {
		t.Fatalf("err = %v", err)
	}
}
