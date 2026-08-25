package model

import "errors"

var (
	ErrPumpNotFound      = errors.New("pump not found")
	ErrStationNotFound   = errors.New("station not found")
	ErrStartFailed       = errors.New("pump start failed")
	ErrNotRunning        = errors.New("pump not running")
	ErrInvalidTransition = errors.New("invalid state transition")
	ErrLevelTimeout      = errors.New("level confirmation timeout")
	ErrWritebackFailed   = errors.New("state writeback failed")
	ErrHandleClosed      = errors.New("record handle already closed")
	ErrStaleSnapshot     = errors.New("stale snapshot")
	ErrOverflowActive    = errors.New("station is in overflow")
)
