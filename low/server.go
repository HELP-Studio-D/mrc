package low

import (
	"errors"
	"fmt"

	cabi "github.com/Edestuss0/MMA/go"
)

func New(cfg cabi.ServerConfig) (*Server, error) {
	native, err := cabi.NewServer(cfg)
	if err != nil {
		return nil, err
	}

	return &Server{
		native: native,
	}, nil
}

func NewWithTLS(cfg cabi.ServerConfig, tls cabi.TLSConfig) (*Server, error) {
	native, err := cabi.NewServerWithTLS(cfg, tls)
	if err != nil {
		return nil, err
	}

	return &Server{
		native: native,
	}, nil
}

func (s *Server) ChangeConfig(cfg cabi.ServerConfig) error {
	if s == nil || s.native == nil {
		return ErrServerNotInitialized
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed || s.nativeClosed {
		return cabi.ErrClosed
	}

	if s.closing {
		return ErrServerClosing
	}

	if !s.started || s.handle == nil {
		return ErrServerNotStarted
	}

	return s.handle.ChangeConfig(cfg)
}

func (s *Server) Start() error {
	if s == nil || s.native == nil {
		return ErrServerNotInitialized
	}

	s.mu.Lock()
	if s.closed || s.nativeClosed {
		s.mu.Unlock()
		return cabi.ErrClosed
	}
	if s.closing {
		s.mu.Unlock()
		return ErrServerClosing
	}
	if s.started {
		s.mu.Unlock()
		return cabi.ErrServerRunning
	}

	if err := s.native.Start(); err != nil {
		s.mu.Unlock()
		return err
	}
	s.started = true

	handle, err := s.native.GetHandle()
	if err == nil {
		s.handle = handle
		s.mu.Unlock()
		return nil
	}

	// Close outside the mutex: native shutdown may wait for callbacks,
	// and a callback may itself attempt to use this Server.
	s.closing = true
	s.mu.Unlock()

	closeErr := s.native.Close()

	s.mu.Lock()
	s.closing = false
	if closeErr == nil {
		s.started = false
		s.nativeClosed = true
		s.closed = true
	}
	s.mu.Unlock()

	return errors.Join(fmt.Errorf("low: get server handle: %w", err), closeErr)
}

func (s *Server) Close() error {
	if s == nil || s.native == nil {
		return nil
	}

	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	if s.closing {
		s.mu.Unlock()
		return ErrServerClosing
	}
	s.closing = true
	nativeClosed := s.nativeClosed
	handle := s.handle
	s.mu.Unlock()

	if !nativeClosed {
		if err := s.native.Close(); err != nil {
			s.mu.Lock()
			s.closing = false
			s.mu.Unlock()
			return err
		}

		s.mu.Lock()
		s.nativeClosed = true
		s.mu.Unlock()
	}

	if handle != nil {
		if err := handle.Close(); err != nil {
			s.mu.Lock()
			s.closing = false
			s.mu.Unlock()
			return err
		}
	}

	s.mu.Lock()
	s.handle = nil
	s.started = false
	s.closed = true
	s.closing = false
	s.mu.Unlock()
	return nil
}

func (s *Server) Handle(route string, handler Handler) error {
	return s.register(func(native *cabi.Server) error {
		return native.Handle(route, handler)
	})
}

func (s *Server) HandleChannel(route string, handler ChannelHandler) error {
	return s.register(func(native *cabi.Server) error {
		return native.RegisterChannelHandler(route, handler)
	})
}

func (s *Server) HandleChannelAsync(route string, handler ChannelHandler) error {
	return s.register(func(native *cabi.Server) error {
		return native.RegisterAsyncChannelHandler(route, handler)
	})
}

func (s *Server) OnChannelConnect(handler ChannelHandler) error {
	return s.register(func(native *cabi.Server) error {
		return native.RegisterOnChannelConnectHandler(handler)
	})
}

func (s *Server) OnChannelDisconnect(handler ChannelHandler) error {
	return s.register(func(native *cabi.Server) error {
		return native.RegisterOnChannelDisconnectHandler(handler)
	})
}

func (s *Server) OnChannelConnectAsync(handler ChannelHandler) error {
	return s.register(func(native *cabi.Server) error {
		return native.RegisterOnChannelConnectAsyncHandler(handler)
	})
}

func (s *Server) OnChannelDisconnectAsync(handler ChannelHandler) error {
	return s.register(func(native *cabi.Server) error {
		return native.RegisterOnChannelDisconnectAsyncHandler(handler)
	})
}

func (s *Server) SendToChannel(connectionID uint32, message Response) error {
	if s == nil || s.native == nil {
		return ErrServerNotInitialized
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed || s.nativeClosed {
		return cabi.ErrClosed
	}

	if s.closing {
		return ErrServerClosing
	}

	if !s.started || s.handle == nil {
		return ErrServerNotStarted
	}

	return s.handle.SendToChannel(connectionID, message)
}

func (s *Server) BoundPort() (int, error) {
	if s == nil || s.native == nil {
		return 0, ErrServerNotInitialized
	}

	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.nativeClosed {
		return 0, cabi.ErrClosed
	}
	if s.closing {
		return 0, ErrServerClosing
	}
	if !s.started {
		return 0, ErrServerNotStarted
	}

	port, err := s.native.BoundPort()
	if err != nil {
		return 0, err
	}
	return int(port), nil
}

func (s *Server) register(fn func(*cabi.Server) error) error {
	if s == nil || s.native == nil {
		return ErrServerNotInitialized
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed || s.nativeClosed {
		return cabi.ErrClosed
	}

	if s.closing {
		return ErrServerClosing
	}

	if s.started {
		return ErrServerStarted
	}

	return fn(s.native)
}
