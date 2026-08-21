package model

import "errors"

var (
	ErrNotFound          = errors.New("record not found")
	ErrAlreadyExists     = errors.New("record already exists")
	ErrInvalidInput      = errors.New("invalid input")
	ErrInvalidTransition = errors.New("invalid state transition")
	ErrStaleRevision     = errors.New("stale revision")
	ErrUnavailable       = errors.New("target unavailable")
)
