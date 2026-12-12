package router

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/HELP-Studio-D/mrc/internal/core"
	"github.com/HELP-Studio-D/mrc/low"
)

var (
	ErrInvalidRoute       = errors.New("mrc: invalid route")
	ErrRouteAlreadyExists = errors.New("mrc: route already exists")
	ErrServerStarted      = low.ErrServerStarted
)

// Router owns route registration and middleware chains for one Low server.
type Router struct {
	server  *low.Server
	timeout time.Duration

	mu            sync.RWMutex
	middleware    core.HandlersChain
	routes        map[string]struct{}
	channelRoutes map[string]struct{}
}

// New creates a router attached to an already-created Low server.
func New(server *low.Server, requestTimeout time.Duration) *Router {
	return &Router{
		server:        server,
		timeout:       requestTimeout,
		routes:        make(map[string]struct{}),
		channelRoutes: make(map[string]struct{}),
	}
}

// Use registers middleware for routes registered after this call.
func (r *Router) Use(handlers ...core.HandlerFunc) error {
	if r == nil || r.server == nil {
		return low.ErrServerNotInitialized
	}
	for i, handler := range handlers {
		if handler == nil {
			return fmt.Errorf("%w: nil middleware at index %d", ErrInvalidRoute, i)
		}
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	r.middleware = append(r.middleware, handlers...)
	return nil
}

// Handle registers a route with the current global middleware chain.
func (r *Router) Handle(route string, handlers ...core.HandlerFunc) error {
	return r.handleWith(route, nil, handlers...)
}

func (r *Router) handleWith(route string, groupMiddleware core.HandlersChain, handlers ...core.HandlerFunc) error {
	if r == nil || r.server == nil {
		return low.ErrServerNotInitialized
	}
	route = cleanRoute(route)
	if route == "" || len(handlers) == 0 {
		return ErrInvalidRoute
	}
	for i, handler := range handlers {
		if handler == nil {
			return fmt.Errorf("%w: nil handler at index %d", ErrInvalidRoute, i)
		}
	}
	for i, handler := range groupMiddleware {
		if handler == nil {
			return fmt.Errorf("%w: nil group middleware at index %d", ErrInvalidRoute, i)
		}
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.routes[route]; exists {
		return fmt.Errorf("%w: %q", ErrRouteAlreadyExists, route)
	}
	if _, exists := r.channelRoutes[route]; exists {
		return fmt.Errorf("%w: %q", ErrRouteAlreadyExists, route)
	}

	chain := make(core.HandlersChain, 0, len(r.middleware)+len(groupMiddleware)+len(handlers))
	chain = append(chain, r.middleware...)
	chain = append(chain, groupMiddleware...)
	chain = append(chain, handlers...)

	callback := makeRouteHandler(r.timeout, chain)
	if err := r.server.Handle(route, callback); err != nil {
		return fmt.Errorf("mrc: register route %q: %w", route, err)
	}

	r.routes[route] = struct{}{}
	return nil
}

func (r *Router) HandleChannel(route string, handler core.ChannelHandlerFunc) error {
	return r.handleChannelWithError(route, handler)
}

func (r *Router) HandleChannelAsync(route string, handler core.ChannelHandlerFunc) error {
	if r == nil || r.server == nil {
		return low.ErrServerNotInitialized
	}
	route = cleanRoute(route)
	if route == "" || handler == nil {
		return ErrInvalidRoute
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	
	if _, exists := r.routes[route]; exists {
		return fmt.Errorf("%w: %q", ErrRouteAlreadyExists, route)
	}
	if _, exists := r.channelRoutes[route]; exists {
		return fmt.Errorf("%w: %q", ErrRouteAlreadyExists, route)
	}

	callback := makeChannelRouteHandler(r.server, handler)
	if err := r.server.HandleChannelAsync(route, callback); err != nil {
		return err
	}

	r.channelRoutes[route] = struct{}{}
	return nil
}

func (r *Router) OnChannelDisconnect(handler core.ChannelConnectionHandlerFunc) error {
    if r == nil || r.server == nil {
        return low.ErrServerNotInitialized
    }
    if handler == nil {
        return ErrInvalidRoute
    }

    callback := makeChannelConnectionHandler(handler)

    return r.server.OnChannelDisconnect(callback)
}

func (r *Router) OnChannelConnect(handler core.ChannelConnectionHandlerFunc) error {
    if r == nil || r.server == nil {
        return low.ErrServerNotInitialized
    }
    if handler == nil {
        return ErrInvalidRoute
    }

    callback := makeChannelConnectionHandler(handler)

    return r.server.OnChannelConnect(callback)
}

func (r *Router) OnChannelDisconnectAsync(handler core.ChannelConnectionHandlerFunc) error {
    if r == nil || r.server == nil {
        return low.ErrServerNotInitialized
    }
    if handler == nil {
        return ErrInvalidRoute
    }

    callback := makeChannelConnectionHandler(handler)

    return r.server.OnChannelDisconnectAsync(callback)
}

func (r *Router) OnChannelConnectAsync(handler core.ChannelConnectionHandlerFunc) error {
    if r == nil || r.server == nil {
        return low.ErrServerNotInitialized
    }
    if handler == nil {
        return ErrInvalidRoute
    }

    callback := makeChannelConnectionHandler(handler)

    return r.server.OnChannelConnectAsync(callback)
}

func makeChannelConnectionHandler(handler core.ChannelConnectionHandlerFunc) low.ChannelHandler {
    return func(
        nativeRequest *low.Request,
        connectionID uint32,
    ) error {
        if nativeRequest == nil || connectionID == 0 {
            return errors.New("mrc: invalid channel connection callback")
        }

        ctx := &core.ChannelConnectionContext{
            ConnectionID: connectionID,
            Request: core.NewRequest(
                nativeRequest,
                context.Background(),
            ),
        }

        handler(ctx)
        return nil
    }
}

// HandleChannel registers a high-level channel handler.
func (r *Router) handleChannelWithError(route string, handler core.ChannelHandlerFunc) error {
	if r == nil || r.server == nil {
		return low.ErrServerNotInitialized
	}
	route = cleanRoute(route)
	if route == "" || handler == nil {
		return ErrInvalidRoute
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.routes[route]; exists {
		return fmt.Errorf("%w: %q", ErrRouteAlreadyExists, route)
	}
	if _, exists := r.channelRoutes[route]; exists {
		return fmt.Errorf("%w: %q", ErrRouteAlreadyExists, route)
	}

	callback := makeChannelRouteHandler(r.server, handler)
	if err := r.server.HandleChannel(route, callback); err != nil {
		return fmt.Errorf("mrc: register channel route %q: %w", route, err)
	}
	r.channelRoutes[route] = struct{}{}
	return nil
}

// Group creates a scoped route group. Global middleware is added when each
// route is registered, so groups only store their own middleware chain.
func (r *Router) Group(prefix string, handlers ...core.HandlerFunc) *RouterGroup {
	if r == nil {
		return nil
	}
	middleware := append(core.HandlersChain(nil), handlers...)
	return &RouterGroup{router: r, prefix: cleanRoute(prefix), middleware: middleware}
}

// cabiResponseWriter adapts the low-level response builder to core.Context.
type cabiResponseWriter struct {
	builder *low.ResponseBuilder
}

func (w cabiResponseWriter) AddOption(key, value string) {
	_ = w.addOptionWithError(key, value)
}

func (w cabiResponseWriter) addOptionWithError(key, value string) error {
	if w.builder == nil {
		return errors.New("mrc: response builder is unavailable")
	}
	return w.builder.AddOption(key, value)
}

func (w cabiResponseWriter) SetStatus(status core.Status) {
	_ = w.setStatusWithError(status)
}

func (w cabiResponseWriter) setStatusWithError(status core.Status) error {
	if w.builder == nil {
		return errors.New("mrc: response builder is unavailable")
	}
	return w.builder.SetStatus(low.ResponseOpcode(status))
}

func (w cabiResponseWriter) SetPayload(payload []byte) {
	_ = w.setPayloadWithError(payload)
}

func (w cabiResponseWriter) setPayloadWithError(payload []byte) error {
	if w.builder == nil {
		return errors.New("mrc: response builder is unavailable")
	}
	return w.builder.SetPayload(payload)
}

func makeRouteHandler(timeout time.Duration, handlers core.HandlersChain) low.Handler {
	chain := append(core.HandlersChain(nil), handlers...)

	return func(nativeRequest *low.Request, nativeResponse *low.ResponseBuilder) error {
		if nativeRequest == nil || nativeResponse == nil {
			return errors.New("mrc: invalid native request or response")
		}

		var (
			requestCtx context.Context
			cancel     context.CancelFunc
		)
		if timeout > 0 {
			requestCtx, cancel = context.WithTimeout(context.Background(), timeout)
		} else {
			requestCtx, cancel = context.WithCancel(context.Background())
		}
		defer cancel()

		request := core.NewRequest(nativeRequest, requestCtx)
		ctx := core.NewContext(request, cabiResponseWriter{builder: nativeResponse}, chain)
		defer ctx.Expire()

		ctx.Next()
		return ctx.Err()
	}
}

type channelSender struct {
	server *low.Server
}

func (s channelSender) SendToChannel(connectionID uint32, message core.ChannelMessage) error {
	if s.server == nil {
		return low.ErrServerNotInitialized
	}
	return s.server.SendToChannel(connectionID, low.Response{
		Opcode:  low.StatusMessage,
		ReqID:   message.ReqID,
		Route:   message.Route,
		Payload: message.Payload,
		Options: message.Options,
	})
}

func makeChannelRouteHandler(server *low.Server, handler core.ChannelHandlerFunc) low.ChannelHandler {
	return func(nativeRequest *low.Request, connectionID uint32) error {
		if nativeRequest == nil || connectionID == 0 {
			return errors.New("mrc: invalid channel request")
		}

		requestCtx, cancel := context.WithCancel(context.Background())
		defer cancel()

		ctx := core.NewChannelContext(
			core.NewRequest(nativeRequest, requestCtx),
			connectionID,
			channelSender{server: server},
		)
		defer ctx.Expire()

		handler(ctx)
		return ctx.Err()
	}
}

var _ core.ResponseWriter = cabiResponseWriter{}
