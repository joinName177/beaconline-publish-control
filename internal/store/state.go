package store

import "github.com/joinName177/beaconline-publish-control/internal/model"

type state struct {
	Audiences  map[string]model.Audience
	Displays   map[string]model.Display
	Content    map[string]model.Content
	Runs       map[string]model.PublicationRun
	Deliveries map[string]model.Delivery
	Events     []model.Event
}

func newState() state {
	return state{
		Audiences:  make(map[string]model.Audience),
		Displays:   make(map[string]model.Display),
		Content:    make(map[string]model.Content),
		Runs:       make(map[string]model.PublicationRun),
		Deliveries: make(map[string]model.Delivery),
		Events:     make([]model.Event, 0),
	}
}
