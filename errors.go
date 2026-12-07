package mrc

import (
	"errors"

	"github.com/HELP-Studio-D/mrc/auth"
	"github.com/HELP-Studio-D/mrc/auth/claims"
	"github.com/HELP-Studio-D/mrc/internal/core"
	"github.com/HELP-Studio-D/mrc/low"
	"github.com/HELP-Studio-D/mrc/router"
)

var (
	ErrServerNotInitialized = low.ErrServerNotInitialized
	ErrServerNotStarted     = low.ErrServerNotStarted
	ErrServerStarted        = low.ErrServerStarted
	ErrServerClosing        = low.ErrServerClosing

	ErrEngineClosed  = errors.New("mrc: engine is closed")
	ErrEngineClosing = errors.New("mrc: engine is closing")
	ErrNilContext    = errors.New("mrc: Run requires a non-nil context")

	ErrRouteAlreadyExists = router.ErrRouteAlreadyExists
	ErrInvalidRoute       = router.ErrInvalidRoute

	ErrClaimsNotFound = claims.ErrClaimsNotFound

	ErrAuthNotConfigured          = auth.ErrAuthNotConfigured
	ErrInvalidAuthConfig          = auth.ErrInvalidAuthConfig
	ErrInvalidClaims              = auth.ErrInvalidClaims
	ErrInvalidToken               = auth.ErrInvalidToken
	ErrTokenExpired               = auth.ErrTokenExpired
	ErrTokenMissing               = auth.ErrTokenMissing
	ErrEmptyPassword              = auth.ErrEmptyPassword
	ErrPasswordTooLong            = auth.ErrPasswordTooLong
	ErrInvalidAuthorizationHeader = auth.ErrInvalidAuthorizationHeader

	ErrContextExpired        = core.ErrContextExpired
	ErrResponseAlreadySent   = core.ErrResponseAlreadySent
	ErrResponseUnavailable   = core.ErrResponseUnavailable
	ErrEmptyPayload          = core.ErrEmptyPayload
	ErrChannelContextExpired = core.ErrChannelContextExpired
	ErrChannelUnavailable    = core.ErrChannelUnavailable
)
