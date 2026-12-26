package client

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/codifystudios/podkit/internal/sshconn"
	"github.com/codifystudios/podkit/internal/transport"
)

func (c *Client) configureTransport() error {
	endpoint, err := url.Parse(c.host)
	if err != nil {
		return fmt.Errorf("parse host: %w", err)
	}

	if endpoint.User != nil && endpoint.Scheme != "ssh" ||
		endpoint.RawQuery != "" ||
		endpoint.Fragment != "" {
		return fmt.Errorf("invalid Podman endpoint")
	}

	var sshArgs []string

	switch endpoint.Scheme {
	case "unix":
		if endpoint.Path == "" || endpoint.Host != "" {
			return fmt.Errorf("invalid unix socket endpoint")
		}

		c.baseURL = &url.URL{
			Scheme: "http",
			Host:   "localhost",
		}

	case "ssh":
		opts := c.ssh
		if opts.Identity == "" {
			opts.Identity = c.envIdentity
		}

		sshArgs, err = sshconn.Args(endpoint, opts)
		if err != nil {
			return err
		}

		c.baseURL = &url.URL{
			Scheme: "http",
			Host:   "localhost",
		}

	case "tcp", "http", "https":
		if endpoint.Host == "" {
			return fmt.Errorf("endpoint host is empty")
		}

		c.baseURL = &url.URL{
			Scheme: endpoint.Scheme,
			Host:   endpoint.Host,
			Path:   endpoint.Path,
		}

		if endpoint.Scheme == "tcp" {
			c.baseURL.Scheme = "http"

			if c.tlsConfig != nil {
				c.baseURL.Scheme = "https"
			}
		}

	default:
		return fmt.Errorf(
			"unsupported host scheme: %s",
			endpoint.Scheme,
		)
	}

	if c.tlsConfig != nil && c.baseURL.Scheme != "https" {
		return errors.New("TLS needs a tcp or https endpoint")
	}

	if endpoint.Scheme != "ssh" && c.ssh != (sshconn.Options{}) {
		return errors.New("SSH options need an ssh endpoint")
	}

	if c.httpClient != nil {
		if c.tlsConfig != nil || c.ssh != (sshconn.Options{}) {
			return errors.New("TLS and SSH options cannot be combined with a custom HTTP client")
		}

		return nil
	}

	tr, err := transport.New(endpoint)
	if err != nil {
		return fmt.Errorf("configure transport: %w", err)
	}

	if c.tlsConfig != nil {
		tr.TLSClientConfig = c.tlsConfig
	}

	if sshArgs != nil {
		tr.DialContext = sshconn.Dialer(sshArgs)
	}

	c.httpClient = &http.Client{
		Transport: tr,
	}

	return nil
}
