package model

import "time"

type RunSummary struct {
	RunID      string
	State      RunState
	AudienceID string
	ContentID  string
	Total      int
	Queued     int
	Sent       int
	Accepted   int
	Failed     int
	UpdatedAt  time.Time
}

func (s RunSummary) Complete() bool {
	return s.Total > 0 && s.Accepted+s.Failed == s.Total
}

func (s RunSummary) SuccessRate() float64 {
	if s.Total == 0 {
		return 0
	}
	return float64(s.Accepted) / float64(s.Total)
}

type AudienceSummary struct {
	AudienceID   string
	DisplayCount int
	OnlineCount  int
	PausedCount  int
	OfflineCount int
}

func (s AudienceSummary) Available() bool { return s.OnlineCount > 0 }

type SystemSummary struct {
	Audiences         int
	Displays          int
	OnlineDisplays    int
	ContentItems      int
	OpenRuns          int
	PublishedRuns     int
	PendingDeliveries int
	GeneratedAt       time.Time
}
