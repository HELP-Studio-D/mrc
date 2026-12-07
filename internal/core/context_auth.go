package core

import (
	"time"

	"github.com/HELP-Studio-D/mrc/auth/claims"
)

type Token struct {
	Token     string
	ExpiresAt time.Time
	IssuedAt  time.Time

	Claims map[string]string
}

// SetToken stores the authenticated token in the request context.
func (c *Context) SetToken(token *Token) {
	c.Set(contextTokenKey, token)
}

// Token retrieves the authenticated token.
func (c *Context) Token() (*Token, bool) {
	value, ok := c.Get(contextTokenKey)
	if !ok {
		return nil, false
	}

	token, ok := value.(*Token)
	return token, ok
}

// MustToken retrieves the token or panics.
func (c *Context) MustToken() any {
	return c.MustGet(contextTokenKey)
}

// ClearToken removes the authenticated token.
func (c *Context) ClearToken() {
	c.Delete(contextTokenKey)
}

// SetClaims stores authenticated claims in the request context.
func (c *Context) SetClaims(value *claims.Claims) {
	if value == nil {
		c.Delete(contextClaimsKey)
		return
	}
	c.Set(contextClaimsKey, value)
}

// Claims retrieves authenticated claims.
func (c *Context) Claims() (*claims.Claims, bool) {
	value, exists := c.Get(contextClaimsKey)
	if !exists {
		return nil, false
	}
	result, ok := value.(*claims.Claims)
	return result, ok && result != nil
}

// MustClaims retrieves claims or panics.
func (c *Context) MustClaims() *claims.Claims {
	value, exists := c.Claims()
	if !exists {
		panic(claims.ErrClaimsNotFound)
	}
	return value
}

// ClearClaims removes authenticated claims from the request context.
func (c *Context) ClearClaims() {
	c.Delete(contextClaimsKey)
}
