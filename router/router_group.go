package router

import (
	"strings"
	"sync"

	"github.com/HELP-Studio-D/mrc/internal/core"
)

// RouterGroup scopes routes under a prefix and a middleware chain.
type RouterGroup struct {
	router *Router
	prefix string

	mu         sync.RWMutex
	middleware core.HandlersChain
}


func (g *RouterGroup) Handle(route string, handlers ...core.HandlerFunc) {
	if err := g.handleWithError(route, handlers...); err != nil {
		panic(err)
	}
}

// Handle registers a route inside the group.
func (g *RouterGroup) handleWithError(route string, handlers ...core.HandlerFunc) error {
	if g == nil || g.router == nil {
		return ErrInvalidRoute
	}
	
	g.mu.RLock()

	middleware := append(core.HandlersChain(nil), g.middleware...)
	prefix := g.prefix
	
	g.mu.RUnlock()
	
	return g.router.handleWith(joinRoute(prefix, route), middleware, handlers...)
}

func (g *RouterGroup) Use(handlers ...core.HandlerFunc) {
	if err := g.useWithError(handlers...); err != nil {
		panic(err)
	}
}

// Use appends middleware to this group and its future child groups.
func (g *RouterGroup) useWithError(handlers ...core.HandlerFunc) error {
	if g == nil || g.router == nil {
		return ErrInvalidRoute
	}
	for _, handler := range handlers {
		if handler == nil {
			return ErrInvalidRoute
		}
	}
	g.mu.Lock()
	g.middleware = append(g.middleware, handlers...)
	g.mu.Unlock()
	return nil
}

// Group creates a nested group inheriting this group's middleware.
func (g *RouterGroup) Group(prefix string, handlers ...core.HandlerFunc) *RouterGroup {
	if g == nil {
		return nil
	}
	g.mu.RLock()
	middleware := append(core.HandlersChain(nil), g.middleware...)
	groupPrefix := g.prefix
	g.mu.RUnlock()
	middleware = append(middleware, handlers...)
	return &RouterGroup{
		router:     g.router,
		middleware: middleware,
		prefix:     joinRoute(groupPrefix, prefix),
	}
}

func cleanRoute(route string) string {
	return joinRoute("", route)
}

func joinRoute(prefix, route string) string {
	parts := make([]string, 0, 4)
	for _, value := range []string{prefix, route} {
		for _, part := range strings.Split(value, ".") {
			part = strings.TrimSpace(part)
			if part != "" {
				parts = append(parts, part)
			}
		}
	}
	return strings.Join(parts, ".")
}
