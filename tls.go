package mrc

import (
	"errors"
	"time"
)

type TLSConfig struct {
	CertificatePath  string
	KeyPath          string
	HandshakeTimeout time.Duration
}

func WithTLS(certPath, keyPath string) Option {
	return func(cfg *Config) error {
		if certPath == "" || keyPath == "" {
			return errors.New("mrc: TLS certificate and key are required")
		}

		if cfg.TLS == nil {
			cfg.TLS = &TLSConfig{
				HandshakeTimeout: 10 * time.Second,
			}
		}

		cfg.TLS.CertificatePath = certPath
		cfg.TLS.KeyPath = keyPath

		return nil
	}
}

func WithTLSHandshakeTimeout(timeout time.Duration) Option {
	return func(cfg *Config) error {
		if timeout < time.Millisecond {
			return errors.New("mrc: TLS handshake timeout must be at least 1ms")
		}

		if cfg.TLS == nil {
			cfg.TLS = &TLSConfig{}
		}

		cfg.TLS.HandshakeTimeout = timeout
		return nil
	}
}
