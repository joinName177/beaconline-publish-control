package model

import (
	"strings"
	"time"
)

type DisplayState string

const (
	DisplayOnline  DisplayState = "online"
	DisplayOffline DisplayState = "offline"
	DisplayPaused  DisplayState = "paused"
)

type Display struct {
	ID         string
	Name       string
	AudienceID string
	State      DisplayState
	LastSeenAt time.Time
	Revision   int64
	CurrentRun string
	CreatedAt  time.Time
}

func (d Display) Validate() error {
	if strings.TrimSpace(d.ID) == "" || strings.TrimSpace(d.Name) == "" || strings.TrimSpace(d.AudienceID) == "" {
		return ErrInvalidInput
	}
	if d.State != DisplayOnline && d.State != DisplayOffline && d.State != DisplayPaused {
		return ErrInvalidInput
	}
	return nil
}

func (d Display) CanReceive() bool { return d.State == DisplayOnline }
