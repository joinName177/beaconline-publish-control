package service

import (
	"time"

	"github.com/joinName177/beaconline-publish-control/internal/store"
)

type Clock func() time.Time

type Service struct {
	repository store.Repository
	now        Clock
}

func New(repository store.Repository, clock Clock) *Service {
	if clock == nil {
		clock = time.Now
	}
	return &Service{repository: repository, now: clock}
}

func (s *Service) timestamp() time.Time { return s.now().UTC() }
