package mrc

import (
	"errors"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	cabi "github.com/Edestuss0/MMA/go"
	"github.com/HELP-Studio-D/mrc/auth"
	"github.com/HELP-Studio-D/mrc/low"
	"github.com/HELP-Studio-D/mrc/middleware"
	"github.com/HELP-Studio-D/mrc/router"
)

type engineCloseAttempt struct {
	done chan struct{}
	err  error
}

// Engine assembles MRC modules and owns the High-level server lifecycle.
type Engine struct {
	router *router.Router

	// Public modules.
	Low        low.API
	Auth       *auth.AuthManager
	Middleware *middleware.API

	config *Config

	// Private Low server: lifecycle methods remain owned by Engine.
	server *low.Server

	mu           sync.Mutex
	started      bool
	closing      bool
	closed       bool
	done         chan struct{}
	closeAttempt *engineCloseAttempt

	systemNotifications bool
	systemLogger        *log.Logger

	ServerConfig
	TLSConfig
}

func newEngineWithOptions(options ...Option) (*Engine, error) {
	cfg, err := DefaultConfig()
	if err != nil {
		return nil, err
	}

	for _, option := range options {
		if option == nil {
			return nil, errors.New("mrc: nil configuration option")
		}
		if err := option(&cfg); err != nil {
			return nil, err
		}
	}
	return newEngine(cfg)
}

func newEngine(cfg Config) (*Engine, error) {
	nativeConfig := toCABIConfig(cfg.Server)

	var (
		server *low.Server
		err    error
	)

	if cfg.TLS == nil {
		server, err = low.New(nativeConfig)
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

		server, err = low.NewWithTLS(nativeConfig, cabi.TLSConfig{
			CertificatePath:  tlsConfig.CertificatePath,
			KeyPath:          tlsConfig.KeyPath,
			HandshakeTimeout: tlsConfig.HandshakeTimeout,
		})
	}
	if err != nil {
		return nil, fmt.Errorf("mrc: create Low server: %w", err)
	}

	output := cfg.SystemOutput
	if output == nil {
		output = os.Stdout
	}

	engine := &Engine{
		server:              server,
		Low:                 server,
		Middleware:          &middleware.API{},
		ServerConfig:        cfg.Server,
		TLSConfig:           TLSConfig{},
		done:                make(chan struct{}),
		router:              router.New(server, cfg.Server.RequestTimeout),
		config:              &cfg,
		systemNotifications: cfg.SystemNotifications,
		systemLogger:        log.New(output, "", 0),
	}
	if cfg.TLS != nil {
		engine.TLSConfig = *cfg.TLS
	}

	return engine, nil
}

func Default() *Engine {
	cfg, err := DefaultConfig()
	if err != nil {
		panic(err)
	}

	cfg.Server.Port = 8080
	cfg.Server.BindIP = "127.0.0.1"

	engine, err := newEngine(cfg)
	
	return engine
}

func (e *Engine) configureAuth(cfg auth.AuthConfig) error {
	if e == nil {
		return auth.ErrAuthNotConfigured
	}

	manager, err := auth.NewAuthManager(cfg)
	if err != nil {
		return err
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed || e.closing {
		return ErrEngineClosed
	}
	if e.started {
		return ErrServerStarted
	}
	e.Auth = manager
	return nil
}

func (e *Engine) systemNotify(level, message string) {
	if e == nil || !e.systemNotifications || e.systemLogger == nil {
		return
	}

	e.systemLogger.Printf(
		"[MRC] %s | %-5s | %s",
		time.Now().Format("2006/01/02 - 15:04:05"),
		level,
		message,
	)
}
