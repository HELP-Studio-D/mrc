package mrc

import (
	"errors"
	"time"

	cabi "github.com/Edestuss0/MMA/go"
)

var (
	ErrServerNotInitialized error = errors.New("Server not initialized")
)

// Run function for start a server
func (e *Engine) Run() error {
	if err := e.start(); err != nil {
		return err
	}

	keepAlive := time.NewTicker(time.Hour)
	defer keepAlive.Stop()

	for {
		select {
		case <-e.done:
			return nil
		case <-keepAlive.C:
		}
	}
}

func (e *Engine) signalDone() {
	e.closeOnce.Do(func() {
		close(e.done)
	})
}

func (e *Engine) Stop() error {
	if e == nil || e.native == nil {
		return ErrServerNotInitialized
	}

	e.lifecycleMu.Lock()
	defer e.lifecycleMu.Unlock()

	e.mu.Lock()

	if e.closed {
		e.mu.Unlock()
		return cabi.ErrClosed
	}

	if !e.started {
		e.mu.Unlock()
		return nil
	}

	e.mu.Unlock()

	handle := e.takeChannelHandle()

	if handle != nil {
		_ = handle.Close()
	}

	err := e.native.Stop()

	e.signalDone()

	return err 
}

// Start starts the underlying native server.
func (e *Engine) start() error {
	if e == nil || e.native == nil {
		return ErrServerNotInitialized
	}

	e.lifecycleMu.Lock()
	defer e.lifecycleMu.Unlock()

	e.mu.Lock()

	if e.closed {
		e.mu.Unlock()
		return cabi.ErrClosed
	}

	if e.started {
		e.mu.Unlock()
		return cabi.ErrServerRunning
	}

	if err := e.native.Start(); err != nil {
		e.mu.Unlock()
		return err
	}

	e.started = true

	handle, err := e.native.GetHandle()
	if err != nil {
		e.mu.Unlock()
		_ = e.native.Stop()
		return err
	}

	e.channelHandleMu.Lock()
	e.channelHandle = handle
	e.channelHandleMu.Unlock()

	e.mu.Unlock()

	return nil
}

// Close releases the native server resources.
func (e *Engine) Close() error {
	if e == nil {
		return nil
	}

	e.lifecycleMu.Lock()
	defer e.lifecycleMu.Unlock()

	e.mu.Lock()

	if e.closed {
		e.mu.Unlock()
		return nil
	}

	e.closed = true
	native := e.native

	e.mu.Unlock()

	handle := e.takeChannelHandle()

	if handle != nil {
		_ = handle.Close()
	}

	if native == nil {
		return ErrServerNotInitialized
	}

	err := native.Close()

	e.signalDone()

	return err
}

func (e *Engine) takeChannelHandle() *cabi.ServerHandle {
	e.channelHandleMu.Lock()
	defer e.channelHandleMu.Unlock()

	handle := e.channelHandle
	e.channelHandle = nil

	return handle
}
