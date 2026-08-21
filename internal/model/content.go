package model

import (
	"strings"
	"time"
)

type ContentKind string

const (
	ContentNotice  ContentKind = "notice"
	ContentAlert   ContentKind = "alert"
	ContentService ContentKind = "service"
)

type Content struct {
	ID        string
	Title     string
	Body      string
	Kind      ContentKind
	Owner     string
	Revision  int64
	Archived  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (c Content) Validate() error {
	if strings.TrimSpace(c.ID) == "" || strings.TrimSpace(c.Title) == "" || strings.TrimSpace(c.Body) == "" || strings.TrimSpace(c.Owner) == "" {
		return ErrInvalidInput
	}
	if c.Kind != ContentNotice && c.Kind != ContentAlert && c.Kind != ContentService {
		return ErrInvalidInput
	}
	return nil
}

func (c Content) Summary() string {
	value := strings.TrimSpace(c.Body)
	if len(value) <= 80 {
		return value
	}
	return value[:77] + "..."
}
