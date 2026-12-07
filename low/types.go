package low

import (
	"sync"

	cabi "github.com/Edestuss0/MMA/go"
)

type Request = cabi.RequestInfo
type Response = cabi.Response
type Option = cabi.Option
type ResponseOpcode = cabi.ResponseOpcode
type ResponseBuilder = cabi.ResponseBuilder

type Handler = cabi.RouteHandler
type ChannelHandler = cabi.ChannelHandler

type Server struct {
	native *cabi.Server

	mu sync.RWMutex

	handle       *cabi.ServerHandle
	started      bool
	closing      bool
	closed       bool
	nativeClosed bool
}

const StatusMessage = cabi.StatusMessage
