package core

import (
	"testing"

	"github.com/HELP-Studio-D/mrc/auth/claims"
)

func TestContextClaims(t *testing.T) {
	ctx := NewContext(nil, nil, nil)
	claims := claims.NewClaims("user-123")
	claims.AddRole("admin")

	ctx.SetClaims(claims)

	got, exists := ctx.Claims()
	if !exists || got.Subject != "user-123" || !got.HasRole("admin") {
		t.Fatal("claims were not stored correctly")
	}

	ctx.ClearClaims()
	if _, exists := ctx.Claims(); exists {
		t.Fatal("claims should have been cleared")
	}
}

func TestContextMustClaimsPanics(t *testing.T) {
	ctx := NewContext(nil, nil, nil)
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	ctx.MustClaims()
}
