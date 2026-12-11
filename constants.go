package mrc

import (
	cabi "github.com/Edestuss0/MMA/go"
	"github.com/HELP-Studio-D/mrc/internal/core"
)

const (
	StatusOK               = core.StatusOK
	StatusBadRequest       = core.StatusBadRequest
	StatusUnauthorized     = core.StatusUnauthorized
	StatusForbidden        = core.StatusForbidden
	StatusNotFound         = core.StatusNotFound
	StatusConflict         = core.StatusConflict
	StatusInternalError    = core.StatusInternalError
	StatusMessage          = core.StatusMessage
	StatusShutdown         = core.StatusShutdown
	StatusChannelConnected = core.StatusChannelConnected
	StatusTimeout          = core.StatusTimeout

	LogLevelError = cabi.LogLevelError
	LogLevelWarn  = cabi.LogLevelWarn
	LogLevelInfo  = cabi.LogLevelInfo
	LogLevelDebug = cabi.LogLevelDebug
	LogLevelTrace = cabi.LogLevelTrace
)
