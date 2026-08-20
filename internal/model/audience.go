package model

import (
	"strings"
	"time"
)

type Audience struct {
	ID        string
	Name      string
	Region    string
	Tags      []string
	CreatedAt time.Time
}

func (a Audience) Validate() error {
	if strings.TrimSpace(a.ID) == "" || strings.TrimSpace(a.Name) == "" || strings.TrimSpace(a.Region) == "" || len(a.Tags) == 0 {
		return ErrInvalidInput
	}
	return nil
}

func (a Audience) HasTag(tag string) bool {
	for _, value := range a.Tags {
		if strings.EqualFold(value, tag) {
			return true
		}
	}
	return false
}
