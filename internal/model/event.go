package model

import "time"

type Event struct {
	ID        string
	Topic     string
	EntityID  string
	Actor     string
	Detail    string
	CreatedAt time.Time
}
