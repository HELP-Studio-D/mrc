package core

import (
	"context"
	"errors"
	"sync"

	cabi "github.com/Edestuss0/MMA/go"
)

type Status = cabi.ResponseOpcode

type HandlerFunc func(*Context)
type HandlersChain []HandlerFunc
type H map[string]any

var (
	ErrContextExpired      = errors.New("mrc: context expired")
	ErrResponseAlreadySent = errors.New("mrc: response already written")
	ErrResponseUnavailable = errors.New("mrc: response is unavailable")
)

type ResponseWriter interface {
	SetStatus(Status)
	SetPayload([]byte)
	AddOption(key, value string)
}

type Context struct {
	// Public info about request
	Request *Request

	// Internal response builder
	response ResponseWriter

	// Middlewares & Handlers
	handlers []HandlerFunc
	index    int
	aborted  bool

	// Current request data
	keys map[string]any

	// Server error
	errors []error

	// Response status
	status       Status
	responseSize int
	written      bool
	writeErr     error

	// Response options, analog HTTP header
	responseOptions map[string]string

	// Live cycle
	active bool

	mu sync.RWMutex
}

func NewContext(request *Request, response ResponseWriter, handlers []HandlerFunc) *Context {
	return &Context{
		Request:         request,
		response:        response,
		handlers:        handlers,
		index:           -1,
		keys:            make(map[string]any),
		responseOptions: make(map[string]string),
		status:          StatusOK,
		active:          true,
	}
}

// Next triggers the remainder of the chain
func (c *Context) Next() {
	if !c.active {
		return
	}

	c.index++

	for c.index < len(c.handlers) && !c.aborted {
		handler := c.handlers[c.index]
		handler(c)
		c.index++
	}
}

// Abort terminates the execution of the chain
func (c *Context) Abort() {
	if !c.active {
		return
	}

	c.aborted = true
}

// IsAborted checks whether the chain has been aborted
func (c *Context) IsAborted() bool {
	return c.aborted
}

// Context returns the request's standard context.Context
func (c *Context) Context() context.Context {
	if c == nil || c.Request == nil {
		return context.Background()
	}
	return c.Request.Context()
}

// Active reports whether the context can still be used.
func (c *Context) Active() bool {
	if c == nil {
		return false
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.active
}

// Set stores data within the current request.
func (c *Context) Set(key string, value any) {
	if c == nil {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.active {
		return
	}

	if c.keys == nil {
		c.keys = make(map[string]any)
	}

	c.keys[key] = value
}

// Get retrieves data from the current request.
func (c *Context) Get(key string) (any, bool) {
	if c == nil {
		return nil, false
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.active {
		return nil, false
	}

	value, exists := c.keys[key]
	return value, exists
}

func (c *Context) GetString(key string) string {
	value, exists := c.Get(key)
	if !exists {
		return ""
	}

	valueStr, ok := value.(string)
	if !ok {
		return ""
	}

	return valueStr
}

func (c *Context) GetInt(key string) int {
	value, exists := c.Get(key)
	if !exists {
		return 0
	}

	valueInt, ok := value.(int)
	if !ok {
		return 0
	}

	return valueInt
}

func (c *Context) GetBool(key string) bool {
	value, exists := c.Get(key)
	if !exists {
		return false
	}

	valueBool, ok := value.(bool)
	if !ok {
		return false
	}

	return valueBool
}

func (c *Context) GetFloat32(key string) float32 {
	value, exists := c.Get(key)
	if !exists {
		return 0.0
	}

	valueF32, ok := value.(float32)
	if !ok {
		return 0.0
	}

	return valueF32
}

func (c *Context) GetFloat64(key string) float64 {
	value, exists := c.Get(key)
	if !exists {
		return 0.0
	}

	valueF64, ok := value.(float64)
	if !ok {
		return 0.0
	}

	return valueF64
}

// MustGet retrieves data or panics.
func (c *Context) MustGet(key string) any {
	value, exists := c.Get(key)
	if !exists {
		panic("mrc: key does not exist: " + key)
	}

	return value
}

// Delete removes data from the current request.
func (c *Context) Delete(key string) {
	if c == nil {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.active {
		return
	}

	delete(c.keys, key)
}

// Error stores a server error
func (c *Context) Error(err error) {
	if !c.active {
		return
	}

	if err == nil {
		return
	}

	c.errors = append(c.errors, err)
}

// Errors returns the errors for the current request
func (c *Context) Errors() []error {
	return append([]error(nil), c.errors...)
}

// Written indicates whether the response payload has been generated.
func (c *Context) Written() bool {
	return c.written
}

// ResponseStatus returns the current status.
func (c *Context) ResponseStatus() Status {
	return c.status
}

// ResponseSize returns the size of the outgoing payload.
func (c *Context) ResponseSize() int {
	return c.responseSize
}

// Err returns the first error produced while writing the response.
func (c *Context) Err() error {
	if c == nil {
		return ErrContextExpired
	}
	return c.writeErr
}

func (c *Context) Expire() {
	if c == nil {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.active = false
	c.response = nil
	c.handlers = nil
	c.keys = nil
	c.errors = nil
	c.responseOptions = nil
	c.Request = nil
}
