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

func assertPanicsWithError(t *testing.T, fn func(), expected error) {
	t.Helper()

	var recovered any

	func() {
		defer func() {
			recovered = recover()
		}()

		fn()
	}()

	if recovered == nil {
		t.Fatal("expected panic, but no panic occurred")
	}

	err, ok := recovered.(error)
	if !ok {
		t.Fatalf("expected error panic, got %T: %v", recovered, recovered)
	}

	if !errors.Is(err, expected) {
		t.Fatalf("expected panic with %v, got %v", expected, err)
	}
}

func TestConfigureAuth(t *testing.T) {
	engine := &Engine{}

	engine.ConfigureAuth(testEngineAuthConfig())

	if engine.Auth == nil {
		t.Fatal("engine.Auth is nil")
	}
}

func TestConfigureAuthRejectsStartedEngine(t *testing.T) {
	engine := &Engine{started: true}

	assertPanicsWithError(t, func() {
		engine.ConfigureAuth(testEngineAuthConfig())
	}, ErrServerStarted)

	if engine.Auth != nil {
		t.Fatal("engine.Auth must remain nil")
	}
}

func TestConfigureAuthRejectsClosedEngine(t *testing.T) {
	engine := &Engine{closed: true}

	assertPanicsWithError(t, func() {
		engine.ConfigureAuth(testEngineAuthConfig())
	}, ErrEngineClosed)

	if engine.Auth != nil {
		t.Fatal("engine.Auth must remain nil")
	}
}

func TestConfigureAuthRejectsInvalidConfig(t *testing.T) {
	engine := &Engine{}

	cfg := testEngineAuthConfig()
	cfg.Password.BcryptCost = bcrypt.MaxCost + 1

	assertPanicsWithError(t, func() {
		engine.ConfigureAuth(cfg)
	}, ErrInvalidAuthConfig)

	if engine.Auth != nil {
		t.Fatal("engine.Auth must remain nil")
	}
}
