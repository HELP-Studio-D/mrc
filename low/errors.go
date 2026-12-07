package low

import (
	"errors"

	cabi "github.com/Edestuss0/MMA/go"
)

var (
	ErrServerNotInitialized = errors.New("low: server not initialized")
	ErrServerNotStarted     = errors.New("low: server is not started")
	ErrServerStarted        = cabi.ErrServerRunning
	ErrServerClosing        = errors.New("low: server is closing")
)
