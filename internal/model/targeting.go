package model

import (
	"sort"
	"strings"
)

type TargetRule struct {
	IncludeTags []string
	ExcludeTags []string
	Regions     []string
}

func (r TargetRule) Normalize() TargetRule {
	r.IncludeTags = normalizeRuleValues(r.IncludeTags)
	r.ExcludeTags = normalizeRuleValues(r.ExcludeTags)
	r.Regions = normalizeRuleValues(r.Regions)
	return r
}

func (r TargetRule) Matches(audience Audience) bool {
	r = r.Normalize()
	if len(r.Regions) > 0 && !containsValue(r.Regions, audience.Region) {
		return false
	}
	for _, tag := range r.ExcludeTags {
		if audience.HasTag(tag) {
			return false
		}
	}
	if len(r.IncludeTags) == 0 {
		return true
	}
	for _, tag := range r.IncludeTags {
		if audience.HasTag(tag) {
			return true
		}
	}
	return false
}

func (r TargetRule) Describe() string {
	r = r.Normalize()
	parts := make([]string, 0, 3)
	if len(r.Regions) > 0 {
		parts = append(parts, "regions="+strings.Join(r.Regions, ","))
	}
	if len(r.IncludeTags) > 0 {
		parts = append(parts, "include="+strings.Join(r.IncludeTags, ","))
	}
	if len(r.ExcludeTags) > 0 {
		parts = append(parts, "exclude="+strings.Join(r.ExcludeTags, ","))
	}
	return strings.Join(parts, ";")
}

func normalizeRuleValues(values []string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0, len(values))
	for _, value := range values {
		normalized := strings.ToLower(strings.TrimSpace(value))
		if normalized != "" && !seen[normalized] {
			seen[normalized] = true
			result = append(result, normalized)
		}
	}
	sort.Strings(result)
	return result
}

func containsValue(values []string, candidate string) bool {
	for _, value := range values {
		if strings.EqualFold(value, candidate) {
			return true
		}
	}
	return false
}
