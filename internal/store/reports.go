package store

import (
	"context"
	"sort"
	"time"

	"github.com/joinName177/beaconline-publish-control/internal/model"
)

func (s *JSONStore) SummarizeRun(_ context.Context, runID string) (model.RunSummary, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	run, exists := s.data.Runs[runID]
	if !exists {
		return model.RunSummary{}, model.ErrNotFound
	}
	summary := model.RunSummary{
		RunID: run.ID, State: run.State, AudienceID: run.AudienceID, ContentID: run.ContentID, UpdatedAt: run.UpdatedAt,
	}
	for _, delivery := range s.data.Deliveries {
		if delivery.RunID != runID {
			continue
		}
		summary.Total++
		if delivery.UpdatedAt.After(summary.UpdatedAt) {
			summary.UpdatedAt = delivery.UpdatedAt
		}
		switch delivery.State {
		case model.DeliveryQueued:
			summary.Queued++
		case model.DeliverySent:
			summary.Sent++
		case model.DeliveryAccepted:
			summary.Accepted++
		case model.DeliveryFailed:
			summary.Failed++
		}
	}
	return summary, nil
}

func (s *JSONStore) SummarizeAudience(_ context.Context, audienceID string) (model.AudienceSummary, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if _, exists := s.data.Audiences[audienceID]; !exists {
		return model.AudienceSummary{}, model.ErrNotFound
	}
	summary := model.AudienceSummary{AudienceID: audienceID}
	for _, display := range s.data.Displays {
		if display.AudienceID != audienceID {
			continue
		}
		summary.DisplayCount++
		switch display.State {
		case model.DisplayOnline:
			summary.OnlineCount++
		case model.DisplayPaused:
			summary.PausedCount++
		case model.DisplayOffline:
			summary.OfflineCount++
		}
	}
	return summary, nil
}

func (s *JSONStore) SystemSummary(_ context.Context, generatedAt time.Time) (model.SystemSummary, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	summary := model.SystemSummary{
		Audiences: len(s.data.Audiences), Displays: len(s.data.Displays), ContentItems: len(s.data.Content), GeneratedAt: generatedAt,
	}
	for _, display := range s.data.Displays {
		if display.State == model.DisplayOnline {
			summary.OnlineDisplays++
		}
	}
	for _, run := range s.data.Runs {
		if run.State == model.RunPublished {
			summary.PublishedRuns++
		} else if run.State != model.RunCanceled {
			summary.OpenRuns++
		}
	}
	for _, delivery := range s.data.Deliveries {
		if !delivery.Terminal() {
			summary.PendingDeliveries++
		}
	}
	return summary, nil
}

func (s *JSONStore) RecentRuns(_ context.Context, limit int) ([]model.PublicationRun, error) {
	if limit < 1 {
		return []model.PublicationRun{}, nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]model.PublicationRun, 0, len(s.data.Runs))
	for _, run := range s.data.Runs {
		items = append(items, run)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].UpdatedAt.After(items[j].UpdatedAt) })
	if len(items) > limit {
		items = items[:limit]
	}
	return items, nil
}
