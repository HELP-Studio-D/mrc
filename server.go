package mrc

import (
	"context"
	"errors"
	"fmt"
)

func (e *Engine) start() error {
	if e == nil || e.server == nil {
		return ErrServerNotInitialized
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	if e.closed || e.closing {
		return ErrEngineClosed
	}
	if e.started {
		return ErrServerStarted
	}
	if err := e.server.Start(); err != nil {
		return err
	}
	e.started = true
	return nil
}

func (e *Engine) run(ctx context.Context) error {
	if ctx == nil {
		return ErrNilContext
	}
	if err := ctx.Err(); err != nil {
		return errors.Join(err, e.close())
	}
	e.systemNotify("INFO", "starting server")

	if err := e.start(); err != nil {
		e.systemNotify("ERROR", "server startup failed: "+err.Error())
		return err
	}

	port, err := e.server.BoundPort()
	if err != nil {
		e.systemNotify("ERROR", "failed to get bound port: "+err.Error())
		return err
	}

	e.systemNotify(
		"INFO",
		fmt.Sprintf("server listening on %s:%d", e.ServerConfig.BindIP, port),
	)

	select {
	case <-e.done:
		return nil
	case <-ctx.Done():
		closeErr := e.close()
		if errors.Is(ctx.Err(), context.Canceled) {
			return closeErr
		}
		return errors.Join(ctx.Err(), closeErr)
	}
}

func (e *Engine) close() error {
	if e == nil {
		return nil
	}

	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return nil
	}
	if e.closing {
		attempt := e.closeAttempt
		e.mu.Unlock()
		if attempt == nil {
			return ErrEngineClosing
		}
		<-attempt.done
		return attempt.err
	}
	if e.server == nil {
		e.mu.Unlock()
		return ErrServerNotInitialized
	}

	attempt := &engineCloseAttempt{done: make(chan struct{})}
	e.closeAttempt = attempt
	e.closing = true
	server := e.server
	e.mu.Unlock()

	err := server.Close()

	e.mu.Lock()
	e.closing = false
	attempt.err = err
	if err == nil {
		e.closed = true
		e.started = false
		close(e.done)
	}
	close(attempt.done)
	e.mu.Unlock()

	return err
}
