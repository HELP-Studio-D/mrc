package mrc

import (
	"context"
)

// New creates a High-level MRC engine from a configuration structure.
func New(cfg Config) (*Engine, error) {
	return newEngine(cfg)
}

// NewWithOptions creates a High-level MRC engine using functional options.
func NewWithOptions(options ...Option) (*Engine, error) {
	return newEngineWithOptions(options...)
}

// Run starts the server and waits until ctx is canceled or Engine.Close is called.
func (e *Engine) Run(ctx context.Context) error {
	return e.run(ctx)
}

// Close stops the server and releases its native resources.
func (e *Engine) Close() {
	if err := e.close(); err != nil {
		e.systemNotify("ERROR", err.Error())
	}
}

// ConfigureAuth configures authentication before the Engine starts.
func (e *Engine) ConfigureAuth(cfg AuthConfig) {
	if err := e.configureAuth(cfg); err != nil {
		panic(err)
	}
}

// ChangeConfig updates the running server configuration.
func (e *Engine) ChangeConfig(config ServerConfig) {
	if e == nil || e.server == nil {
		e.systemNotify("ERROR", ErrServerNotInitialized.Error())
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed || e.closing {
		e.systemNotify("ERROR", ErrEngineClosed.Error())
	}
	if !e.started {
		e.systemNotify("ERROR", ErrServerNotStarted.Error())
	}
	if err := e.server.ChangeConfig(toCABIConfig(config)); err != nil {
		e.systemNotify("ERROR", err.Error())
	}
	e.ServerConfig = config
}

// BoundPort reports the port selected by the OS after the server starts.
func (e *Engine) BoundPort() (int, error) {
	if e == nil || e.server == nil {
		return 0, ErrServerNotInitialized
	}
	return e.server.BoundPort()
}

// Handle registers a high-level route with the router and its middleware chain.
func (e *Engine) Handle(route string, handlers ...HandlerFunc) {
	if e == nil || e.router == nil {
		e.systemNotify("ERROR", ErrServerNotInitialized.Error())
	}

	if err := e.router.Handle(route, handlers...); err != nil {
		e.systemNotify("ERROR", err.Error())
	}
}

// HandleChannel registers a high-level channel handler.
func (e *Engine) HandleChannel(route string, handler ChannelHandlerFunc) {
	if e == nil || e.router == nil {
		e.systemNotify("ERROR", ErrServerNotInitialized.Error())
	}
	
	if err := e.router.HandleChannel(route, handler); err != nil {
		e.systemNotify("ERROR", err.Error())
	}
}

// Group creates a route group with its own prefix and middleware chain.
func (e *Engine) Group(prefix string, handlers ...HandlerFunc) *RouterGroup {
	if e == nil || e.router == nil {
		e.systemNotify("ERROR", ErrServerNotInitialized.Error())
	}
	return e.router.Group(prefix, handlers...)
}

// Use registers global middleware. Engine.Middleware exposes the named module API.
func (e *Engine) Use(handlers ...HandlerFunc) {
    e.router.Use(handlers...)
}

// SendToChannel sends a message to one connection. Connection ID 0 broadcasts.
func (e *Engine) SendToChannel(connectionID uint32, message ChannelMessage) {
	if err := e.sendToChannel(connectionID, message); err != nil {
		e.systemNotify("ERROR", err.Error())
	}
}

// Broadcast sends a message to every connected channel.
func (e *Engine) Broadcast(message ChannelMessage) {
	if err := e.broadcast(message); err != nil {
		e.systemNotify("ERROR", err.Error())
	}
}

func (e *Engine) HandleChannelAsync(route string, handler ChannelHandlerFunc) {
	if err := e.router.HandleChannelAsync(route, handler); err != nil {
		panic(err.Error())
	}
}

func (e *Engine) OnChannelConnect(handler ChannelConnectionHandlerFunc) {
	if err := e.router.OnChannelConnect(handler); err != nil {
		e.systemNotify("ERROR", err.Error())
	}
}

func (e *Engine) OnChannelDisconnect(handler ChannelConnectionHandlerFunc) {
	if err := e.router.OnChannelDisconnect(handler); err != nil {
		e.systemNotify("ERROR", err.Error())
	}
}

func (e *Engine) OnChannelConnectAsync(handler ChannelConnectionHandlerFunc) {
	if err := e.router.OnChannelConnectAsync(handler); err != nil {
		e.systemNotify("ERROR", err.Error())
	}
}

func (e *Engine) OnChannelDisconnectAsync(handler ChannelConnectionHandlerFunc) {
	if err := e.router.OnChannelDisconnectAsync(handler); err != nil {
		e.systemNotify("ERROR", err.Error())
	}
}