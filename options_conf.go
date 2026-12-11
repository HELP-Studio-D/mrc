package mrc

import (
	"errors"
	"fmt"
	"io"
	"time"
)

// Option represents a function that modifies server configuration.
type Option func(*Config) error

// WithBindIP sets the server bind address.
func WithBindIP(ip string) Option {
	return func(cfg *Config) error {
		if ip == "" {
			return fmt.Errorf("mrc: bind IP cannot be empty")
		}

		cfg.Server.BindIP = ip
		return nil
	}
}

// WithPort sets the server port.
func WithPort(port uint16) Option {
	return func(cfg *Config) error {
		cfg.Server.Port = port
		return nil
	}
}

func WithSystemNotifications(enabled bool) Option {
	return func(cfg *Config) error {
		cfg.SystemNotifications = enabled
		return nil
	}
}

func WithSystemOutput(output io.Writer) Option {
	return func(cfg *Config) error {
		if output == nil {
			return errors.New("mrc: nil system notification output")
		}
		cfg.SystemOutput = output
		return nil
	}
}

func WithLoggingConfig(config LoggingConfig) Option {
    return func(cfg *Config) error {
        cfg.Server.LoggingConfig = config
        return nil
    }
}

func WithLoggingConfigEnabled(enabled bool) Option {
	return func (cfg *Config) error {
		cfg.Server.LoggingConfig.Enabled = enabled
		return nil
	}
}

func WithLoggingConfigQueue(capacity uint16) Option {
	return func (cfg *Config) error {
		cfg.Server.LoggingConfig.QueueCapacity = capacity
		return nil
	}
}

func WithLoggingConfigANSI(ansi bool) Option {
	return func (cfg *Config) error {
		cfg.Server.LoggingConfig.Ansi = ansi
		return nil
	}
}

func WithLoggingConfigShowTarget(showTarget bool) Option {
	return func (cfg *Config) error {
		cfg.Server.LoggingConfig.ShowTarget = showTarget
		return nil
	}
}

func WithLoggingConfigLevel(level LogLevel) Option {
	return func (cfg *Config) error {
		cfg.Server.LoggingConfig.Level = level
		return nil
	}
}

// WithMaxInFlight sets the maximum number of concurrent requests.
func WithMaxInFlight(limit uint32) Option {
	return func(cfg *Config) error {
		if limit == 0 {
			return fmt.Errorf("mrc: max in-flight must be greater than zero")
		}

		cfg.Server.MaxInFlight = limit
		return nil
	}
}

// WithMaxBatch sets the maximum batch size.
func WithMaxBatch(limit uint32) Option {
	return func(cfg *Config) error {
		if limit == 0 {
			return fmt.Errorf("mrc: max batch must be greater than zero")
		}

		cfg.Server.MaxBatch = limit
		return nil
	}
}

func WithFramer(framer FramerConfig) Option {
	return func(cfg *Config) error {
		cfg.Server.Framer = FramerConfig{
			MaxMessageLength: framer.MaxMessageLength,
			OpcodePos:        framer.OpcodePos,
			VersionPos:       framer.VersionPos,
			RouteLenPos:      framer.RouteLenPos,
			RouteOrder:       framer.RouteOrder,
			PayloadOrder:     framer.PayloadOrder,
			OptionsOrder:     framer.OptionsOrder,
			OptionsCountPos:  framer.OptionsCountPos,
			OptionsKeyFirst:  framer.OptionsKeyFirst,
			HeaderLength:     framer.HeaderLength,
			BigBytesConfig:   framer.BigBytesConfig,
		}

		return nil
	}
}

func WithMaxConnections(limit uint32) Option {
	return func(cfg *Config) error {
		if limit <= 0 {
			return fmt.Errorf("mrc: limit must be greater than zero")
		}

		cfg.Server.MaxConnections = limit
		return nil
	}
}

func WithDrainTimeout(newTimeout time.Duration) Option {
	return func(cfg *Config) error {
		cfg.Server.DrainTimeout = newTimeout
		return nil
	}
}

func WithShutdownGrace(newGrace time.Duration) Option {
	return func(cfg *Config) error {
		cfg.Server.ShutdownGrace = newGrace
		return nil
	}
}

func WithRequestTimeout(newTimeout time.Duration) Option {
	return func(cfg *Config) error {
		cfg.Server.RequestTimeout = newTimeout
		return nil
	}
}

// WithWriteTimeout sets the maximum time allowed for writing a response.
func WithWriteTimeout(timeout time.Duration) Option {
	return func(cfg *Config) error {
		if timeout < 0 {
			return fmt.Errorf("mrc: write timeout cannot be negative")
		}
		cfg.Server.WriteTimeout = timeout
		return nil
	}
}

// WithSocketBackoff sets the delay before retrying a failed socket operation.
func WithSocketBackoff(backoff time.Duration) Option {
	return func(cfg *Config) error {
		if backoff < 0 {
			return fmt.Errorf("mrc: socket backoff cannot be negative")
		}
		cfg.Server.SocketBackoff = backoff
		return nil
	}
}
