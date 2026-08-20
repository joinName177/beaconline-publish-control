package model

import "time"

type DeliveryState string

const (
	DeliveryQueued   DeliveryState = "queued"
	DeliverySent     DeliveryState = "sent"
	DeliveryAccepted DeliveryState = "accepted"
	DeliveryFailed   DeliveryState = "failed"
)

type Delivery struct {
	ID          string
	RunID       string
	DisplayID   string
	State       DeliveryState
	Attempt     int
	Message     string
	Revision    int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeliveredAt time.Time
}

func (d Delivery) Terminal() bool  { return d.State == DeliveryAccepted || d.State == DeliveryFailed }
func (d Delivery) Retryable() bool { return d.State == DeliveryFailed && d.Attempt < 3 }
