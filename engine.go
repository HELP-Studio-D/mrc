package mrc

import (
	"errors"
	"fmt"
	"sync"
	"time"

	cabi "github.com/Edestuss0/MMA/go"
)

type Engine struct {
	// Native is the underlying Rust server.
	native *cabi.Server

	// Middleware contains globally registered middleware.
	middleware HandlersChain

	// Routes stores registered route names.
	routes map[string]struct{}

	// Routes for channel
	channelRoutes map[string]struct{}

	// Support for channel
	channelHandleMu sync.RWMutex
	channelHandle   *cabi.ServerHandle

	// Protects engine state.
	mu          sync.Mutex
	lifecycleMu sync.RWMutex

	// Request timeout.
	requestTimeout time.Duration

	done      chan struct{}
	closeOnce sync.Once

	// Indicates whether the server has started.
	started bool

	// Indicates whether the engine has been closed.
	closed bool

	// Add more methods to engine
	ServerConfig
	RouterGroup
	TLSConfig
	Auth *AuthManager
}

// NewWithOptions creates a server using functional options.
func NewWithOptions(options ...Option) (*Engine, error) {
	cfg, err := DefaultConfig()
	if err != nil {
		return nil, err
	}

	for _, option := range options {
		if option == nil {
			return nil, fmt.Errorf("mrc: nil configuration option")
		}

		if err := option(&cfg); err != nil {
			return nil, err
		}
	}

	return New(cfg)
}

// New creates a server using a configuration structure.
func New(cfg Config) (*Engine, error) {
	nativeConfig := toCABIConfig(cfg.Server)

    var (
        native *cabi.Server
        err    error
    )

    if cfg.TLS == nil {
        native, err = cabi.NewServer(nativeConfig)
    } else {
        tlsConfig := *cfg.TLS

        if tlsConfig.CertificatePath == "" || tlsConfig.KeyPath == "" {
            return nil, errors.New("mrc: TLS certificate and key are required")
        }

        if tlsConfig.HandshakeTimeout == 0 {
            tlsConfig.HandshakeTimeout = 10 * time.Second
        }

        if tlsConfig.HandshakeTimeout < time.Millisecond {
            return nil, errors.New("mrc: invalid TLS handshake timeout")
        }

        native, err = cabi.NewServerWithTLS(
            nativeConfig,
            cabi.TLSConfig{
                CertificatePath:  tlsConfig.CertificatePath,
                KeyPath:          tlsConfig.KeyPath,
                HandshakeTimeout: tlsConfig.HandshakeTimeout,
            },
        )
    }

    if err != nil {
        return nil, fmt.Errorf("mrc: create native server: %w", err)
    }

    engine := &Engine{
        ServerConfig:  cfg.Server,
        native:        native,
        routes:        make(map[string]struct{}),
        channelRoutes: make(map[string]struct{}),
        done:          make(chan struct{}),
        requestTimeout: cfg.Server.RequestTimeout,
    }

    if cfg.TLS != nil {
        engine.TLSConfig = *cfg.TLS
    }

    engine.RouterGroup = RouterGroup{
        engine: engine,
    }

    return engine, nil
}

func (e *Engine) BoundPort() (int, error) {
	if e == nil || e.native == nil {
		return 0, ErrServerNotInitialized
	}

	p, err := e.native.BoundPort()
	if err != nil {
		return 0, err
	}

	return int(p), nil
}

func (e *Engine) ChangeConfig(newConfig ServerConfig) error {
	if e == nil || e.native == nil {
		return ErrServerNotInitialized
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	if e.closed {
		return cabi.ErrClosed
	}

	if !e.started {
		return errors.New("mrc: server is not running")
	}

	handle, err := e.native.GetHandle()
	if err != nil {
		return err
	}
	defer handle.Close()

	if err := handle.ChangeConfig(toCABIConfig(newConfig)); err != nil {
		return err
	}

	// Update the Go-side configuration only after native success.
	e.ServerConfig = newConfig

	return nil
}
