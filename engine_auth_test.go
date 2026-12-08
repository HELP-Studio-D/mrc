package mrc

import (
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
	engine.ConfigureAuth(testEngineAuthConfig())

	if engine.Auth == nil {
		t.Fatal("engine.Auth is nil")
	}
}

func TestConfigureAuthRejectsStartedEngine(t *testing.T) {
	engine := &Engine{started: true, done: make(chan struct{})}
	engine.ConfigureAuth(testEngineAuthConfig())
}

func TestConfigureAuthRejectsClosedEngine(t *testing.T) {
	engine := &Engine{closed: true, done: make(chan struct{})}
	engine.ConfigureAuth(testEngineAuthConfig())
}

func TestConfigureAuthRejectsInvalidConfig(t *testing.T) {
	engine := &Engine{done: make(chan struct{})}
	cfg := testEngineAuthConfig()
	cfg.Password.BcryptCost = bcrypt.MaxCost + 1
	engine.ConfigureAuth(cfg)
}
