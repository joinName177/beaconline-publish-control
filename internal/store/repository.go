package store

import (
	"context"

	"github.com/joinName177/beaconline-publish-control/internal/model"
)

type Repository interface {
	CreateAudience(context.Context, model.Audience) error
	GetAudience(context.Context, string) (model.Audience, error)
	ListAudiences(context.Context) ([]model.Audience, error)
	CreateDisplay(context.Context, model.Display) error
	GetDisplay(context.Context, string) (model.Display, error)
	ListDisplaysForAudience(context.Context, string) ([]model.Display, error)
	UpdateDisplay(context.Context, model.Display, int64) (model.Display, error)
	CreateContent(context.Context, model.Content) error
	GetContent(context.Context, string) (model.Content, error)
	ListContent(context.Context) ([]model.Content, error)
	UpdateContent(context.Context, model.Content, int64) (model.Content, error)
	CreateRun(context.Context, model.PublicationRun) error
	GetRun(context.Context, string) (model.PublicationRun, error)
	ListRuns(context.Context) ([]model.PublicationRun, error)
	UpdateRun(context.Context, model.PublicationRun, int64) (model.PublicationRun, error)
	CreateDelivery(context.Context, model.Delivery) error
	GetDelivery(context.Context, string) (model.Delivery, error)
	ListDeliveriesForRun(context.Context, string) ([]model.Delivery, error)
	UpdateDelivery(context.Context, model.Delivery, int64) (model.Delivery, error)
	AppendEvent(context.Context, model.Event) error
	ListEvents(context.Context, string) ([]model.Event, error)
}
