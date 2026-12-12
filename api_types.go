package mrc

import (
	"context"

	"github.com/HELP-Studio-D/mrc/auth"
	"github.com/HELP-Studio-D/mrc/auth/claims"
	"github.com/HELP-Studio-D/mrc/internal/core"
	"github.com/HELP-Studio-D/mrc/low"
	"github.com/HELP-Studio-D/mrc/middleware"
	"github.com/HELP-Studio-D/mrc/router"
)

type (
	Status                       = core.Status
	HandlerFunc                  = core.HandlerFunc
	HandlersChain                = core.HandlersChain
	H                            = core.H
	Context                      = core.Context
	ResponseWriter               = core.ResponseWriter
	Request                      = core.Request
	Token                        = core.Token
	RouteHandler                 = low.Handler
	RequestOption                = core.RequestOption
	ChannelContext               = core.ChannelContext
	ChannelMessage               = core.ChannelMessage
	ChannelHandlerFunc           = core.ChannelHandlerFunc
	ChannelConnectionContext     = core.ChannelConnectionContext
	ChannelConnectionHandlerFunc = core.ChannelConnectionHandlerFunc
	Claims                       = claims.Claims
	AuthManager                  = auth.AuthManager
	AuthConfig                   = auth.AuthConfig
	TokenExtractor               = auth.TokenExtractor
	LogConf                      = middleware.LogConf
	LogFormatter                 = middleware.LogFormatter
	LogFormatterParams           = middleware.LogFormatterParams
	Skipper                      = middleware.Skipper
	RecoveryFunc                 = middleware.RecoveryFunc
	JWTConfig                    = auth.JWTConfig
	PasswordConfig               = auth.PasswordConfig
	RouterGroup                  = router.RouterGroup
)

// NewContext creates a Context. It is primarily useful for custom integrations
// and tests; normal applications receive Context values from registered handlers.
func NewContext(request *Request, response core.ResponseWriter, handlers []HandlerFunc) *Context {
	return core.NewContext(request, response, handlers)
}

// NewRequest converts an MMA callback request into an owned MRC request.
func NewRequest(source *low.Request, ctx context.Context) *Request {
	return core.NewRequest(source, ctx)
}

// NewClaims creates claims for a user.
func NewClaims(subject string) *Claims {
	return claims.NewClaims(subject)
}

// NewAuthManager creates an independent authentication manager.
// Use Engine.ConfigureAuth when the manager should be exposed as Engine.Auth.
func NewAuthManager(cfg AuthConfig) (*AuthManager, error) {
	return auth.NewAuthManager(cfg)
}

// ExtractBearerToken extracts a JWT from an Authorization header.
func ExtractBearerToken(authorization string) (string, error) {
	return auth.ExtractBearerToken(authorization)
}
