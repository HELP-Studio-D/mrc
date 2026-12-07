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
func (e *Engine) Close() error {
	return e.close()
}

// ConfigureAuth configures authentication before the Engine starts.
func (e *Engine) ConfigureAuth(cfg AuthConfig) error {
	return e.configureAuth(cfg)
}

// ChangeConfig updates the running server configuration.
func (e *Engine) ChangeConfig(config ServerConfig) error {
	if e == nil || e.server == nil {
		return ErrServerNotInitialized
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed || e.closing {
		return ErrEngineClosed
	}
	if !e.started {
		return ErrServerNotStarted
	}
	if err := e.server.ChangeConfig(toCABIConfig(config)); err != nil {
		return err
	}
	e.ServerConfig = config
	return nil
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
		panic(ErrServerNotInitialized)
	}

	e.router.Handle(route, handlers...)
}

// HandleChannel registers a high-level channel handler.
func (e *Engine) HandleChannel(route string, handler ChannelHandlerFunc) {
	if e == nil || e.router == nil {
		panic(ErrServerNotInitialized)
	}
	
	e.router.HandleChannel(route, handler)
}

// Group creates a route group with its own prefix and middleware chain.
func (e *Engine) Group(prefix string, handlers ...HandlerFunc) *RouterGroup {
	if e == nil || e.router == nil {
		return nil
	}
	return e.router.Group(prefix, handlers...)
}

// Use registers global middleware. Engine.Middleware exposes the named module API.
func (e *Engine) Use(handlers ...HandlerFunc) {
    e.router.Use(handlers...)
}

// SendToChannel sends a message to one connection. Connection ID 0 broadcasts.
func (e *Engine) SendToChannel(connectionID uint32, message ChannelMessage) {
	e.sendToChannel(connectionID, message)
}

// Broadcast sends a message to every connected channel.
func (e *Engine) Broadcast(message ChannelMessage) {
	e.broadcast(message)
}
