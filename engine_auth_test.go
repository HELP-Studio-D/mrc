package mrc

import (
	"errors"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func testEngineAuthConfig() AuthConfig {
	return AuthConfig{
		JWT: JWTConfig{
			SigningKey: []byte("01234567890123456789012345678901"),
			AccessTTL:  time.Hour,
		},
	}
}

func TestConfigureAuth(t *testing.T) {
	engine := &Engine{done: make(chan struct{})}
	if err := engine.ConfigureAuth(testEngineAuthConfig()); err != nil {
		t.Fatalf("ConfigureAuth() error = %v", err)
	}
	if engine.Auth == nil {
		t.Fatal("engine.Auth is nil")
	}
}

func TestConfigureAuthRejectsStartedEngine(t *testing.T) {
	engine := &Engine{started: true, done: make(chan struct{})}
	err := engine.ConfigureAuth(testEngineAuthConfig())
	if !errors.Is(err, ErrServerStarted) {
		t.Fatalf("expected ErrServerStarted, got %v", err)
	}
}

func TestConfigureAuthRejectsClosedEngine(t *testing.T) {
	engine := &Engine{closed: true, done: make(chan struct{})}
	err := engine.ConfigureAuth(testEngineAuthConfig())
	if !errors.Is(err, ErrEngineClosed) {
		t.Fatalf("expected ErrEngineClosed, got %v", err)
	}
}

func TestConfigureAuthRejectsInvalidConfig(t *testing.T) {
	engine := &Engine{done: make(chan struct{})}
	cfg := testEngineAuthConfig()
	cfg.Password.BcryptCost = bcrypt.MaxCost + 1
	if err := engine.ConfigureAuth(cfg); !errors.Is(err, ErrInvalidAuthConfig) {
		t.Fatalf("expected ErrInvalidAuthConfig, got %v", err)
	}
}
