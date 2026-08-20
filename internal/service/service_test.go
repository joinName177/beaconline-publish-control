package service

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/joinName177/beaconline-publish-control/internal/model"
	"github.com/joinName177/beaconline-publish-control/internal/store"
)

func newTestService(t *testing.T) *Service {
	t.Helper()
	repository, err := store.Open(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	return New(repository, func() time.Time { return time.Date(2026, 8, 20, 8, 0, 0, 0, time.UTC) })
}

func setupAudience(t *testing.T, service *Service) model.Audience {
	t.Helper()
	audience, err := service.CreateAudience(context.Background(), CreateAudienceInput{Name: "Metro", Region: "east", Tags: []string{"metro"}, Actor: "ops"})
	if err != nil {
		t.Fatal(err)
	}
	return audience
}

func setupContent(t *testing.T, service *Service) model.Content {
	t.Helper()
	content, err := service.CreateContent(context.Background(), CreateContentInput{Title: "Water service", Body: "Service work is scheduled.", Kind: model.ContentService, Owner: "ops"})
	if err != nil {
		t.Fatal(err)
	}
	return content
}
