package service

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/joinName177/beaconline-publish-control/internal/model"
)

type PlannedAudience struct {
	Audience     model.Audience
	DisplayCount int
	OnlineCount  int
	Eligible     bool
	Reason       string
}

type PublicationPlan struct {
	ContentID   string
	Rule        model.TargetRule
	Audiences   []PlannedAudience
	GeneratedAt time.Time
}

func (p PublicationPlan) EligibleAudienceIDs() []string {
	ids := make([]string, 0)
	for _, audience := range p.Audiences {
		if audience.Eligible {
			ids = append(ids, audience.Audience.ID)
		}
	}
	return ids
}

func (p PublicationPlan) IneligibleReasons() map[string]string {
	reasons := make(map[string]string)
	for _, audience := range p.Audiences {
		if !audience.Eligible {
			reasons[audience.Audience.ID] = audience.Reason
		}
	}
	return reasons
}

func (s *Service) PlanPublication(ctx context.Context, contentID string, rule model.TargetRule) (PublicationPlan, error) {
	content, err := s.repository.GetContent(ctx, contentID)
	if err != nil {
		return PublicationPlan{}, err
	}
	if content.Archived {
		return PublicationPlan{}, model.ErrInvalidTransition
	}
	audiences, err := s.repository.ListAudiences(ctx)
	if err != nil {
		return PublicationPlan{}, err
	}
	normalized := rule.Normalize()
	plan := PublicationPlan{ContentID: content.ID, Rule: normalized, Audiences: make([]PlannedAudience, 0, len(audiences)), GeneratedAt: s.timestamp()}
	for _, audience := range audiences {
		entry := PlannedAudience{Audience: audience}
		if !normalized.Matches(audience) {
			entry.Reason = "target rule does not match"
			plan.Audiences = append(plan.Audiences, entry)
			continue
		}
		displays, err := s.repository.ListDisplaysForAudience(ctx, audience.ID)
		if err != nil {
			return PublicationPlan{}, err
		}
		entry.DisplayCount = len(displays)
		for _, display := range displays {
			if display.CanReceive() {
				entry.OnlineCount++
			}
		}
		if entry.OnlineCount == 0 {
			entry.Reason = "no online displays"
		} else {
			entry.Eligible = true
			entry.Reason = "eligible"
		}
		plan.Audiences = append(plan.Audiences, entry)
	}
	sort.Slice(plan.Audiences, func(i, j int) bool {
		return strings.Compare(plan.Audiences[i].Audience.Name, plan.Audiences[j].Audience.Name) < 0
	})
	return plan, nil
}

func (s *Service) SchedulePlannedRuns(ctx context.Context, contentID string, rule model.TargetRule, requestedBy string, priority int, when time.Time) ([]model.PublicationRun, error) {
	plan, err := s.PlanPublication(ctx, contentID, rule)
	if err != nil {
		return nil, err
	}
	items := make([]model.PublicationRun, 0)
	for _, audience := range plan.Audiences {
		if !audience.Eligible {
			continue
		}
		run, err := s.ScheduleRun(ctx, ScheduleRunInput{
			ContentID: contentID, AudienceID: audience.Audience.ID, RequestedBy: requestedBy, Priority: priority, ScheduledFor: when,
		})
		if err != nil {
			return nil, err
		}
		items = append(items, run)
	}
	if len(items) == 0 {
		return nil, model.ErrUnavailable
	}
	return items, nil
}
