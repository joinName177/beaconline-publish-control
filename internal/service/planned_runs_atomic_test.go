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

var errBatchWriteInterrupted = errors.New("planned run batch write interrupted")

type runBatchRepository interface {
	CreateRuns(context.Context, []model.PublicationRun) error
}

type interruptedPlannedRunStore struct {
	store.Repository
	individualWrites int
}

func (s *interruptedPlannedRunStore) CreateRun(ctx context.Context, run model.PublicationRun) error {
	s.individualWrites++
	if s.individualWrites == 2 {
		return errBatchWriteInterrupted
	}
	return s.Repository.CreateRun(ctx, run)
}

func (s *interruptedPlannedRunStore) CreateRuns(context.Context, []model.PublicationRun) error {
	return errBatchWriteInterrupted
}

func TestSchedulePlannedRunsDoesNotPersistPartialBatchAfterWriteFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	repository, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	current := time.Date(2026, 8, 21, 10, 0, 0, 0, time.UTC)
	service := New(&interruptedPlannedRunStore{Repository: repository}, func() time.Time {
		current = current.Add(time.Minute)
		return current
	})
	first := setupAudience(t, service)
	second, err := service.CreateAudience(context.Background(), CreateAudienceInput{
		Name: "Harbor", Region: "east", Tags: []string{"metro"}, Actor: "ops",
	})
	if err != nil {
		t.Fatal(err)
	}
	content := setupContent(t, service)
	for _, audience := range []model.Audience{first, second} {
		if _, err := service.RegisterDisplay(context.Background(), RegisterDisplayInput{Name: audience.Name + " board", AudienceID: audience.ID, Actor: "ops"}); err != nil {
			t.Fatal(err)
		}
	}

	_, err = service.SchedulePlannedRuns(context.Background(), content.ID, model.TargetRule{IncludeTags: []string{"metro"}}, "ops", 3, current.Add(time.Hour))
	if !errors.Is(err, errBatchWriteInterrupted) {
		t.Fatalf("schedule planned runs error = %v, want interrupted batch write", err)
	}
	runs, err := repository.ListRuns(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 0 {
		t.Fatalf("runs persisted after failed planned batch = %d, want 0", len(runs))
	}
	if _, ok := any(repository).(runBatchRepository); !ok {
		t.Fatal("JSON store does not support atomic planned-run batches")
	}
}
