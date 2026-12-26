package client

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"os"
)

// WithSSHIdentity sets the private key for an ssh endpoint. Without it the
// agent and the ssh configuration apply.
func WithSSHIdentity(path string) Option {
	return func(c *Client) error {
		if path == "" {
			return errors.New("identity path must not be empty")
		}

		c.ssh.Identity = path
		return nil
	}
}

// WithSSHKnownHosts sets the file that holds the trusted host keys.
func WithSSHKnownHosts(path string) Option {
	return func(c *Client) error {
		if path == "" {
			return errors.New("known hosts path must not be empty")
		}

		c.ssh.KnownHosts = path
		return nil
	}
}

// WithTLSConfig sets the TLS configuration of a tcp or https endpoint.
func WithTLSConfig(config *tls.Config) Option {
	return func(c *Client) error {
		if config == nil {
			return errors.New("TLS config must not be nil")
		}

		c.tlsConfig = config.Clone()
		return nil
	}
}

// WithTLSFiles configures TLS from PEM files. caFile replaces the system
// roots and may be empty. certFile and keyFile authenticate the client and
// are given together or not at all.
func WithTLSFiles(caFile, certFile, keyFile string) Option {
	return func(c *Client) error {
		config := &tls.Config{MinVersion: tls.VersionTLS12}

		if caFile != "" {
			data, err := os.ReadFile(caFile)
			if err != nil {
				return fmt.Errorf("read CA: %w", err)
			}

			config.RootCAs = x509.NewCertPool()
			if !config.RootCAs.AppendCertsFromPEM(data) {
				return fmt.Errorf("no certificate found in %s", caFile)
			}
		}

		if certFile != "" || keyFile != "" {
			cert, err := tls.LoadX509KeyPair(certFile, keyFile)
			if err != nil {
				return fmt.Errorf("load client certificate: %w", err)
			}

			config.Certificates = []tls.Certificate{cert}
		}

		c.tlsConfig = config
		return nil
	}
}
