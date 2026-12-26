package client

import (
	"context"

	"github.com/codifystudios/podkit/api/types/secret"
	secretsapi "github.com/codifystudios/podkit/internal/api/secrets"
)

func (c *Client) secretsAPI() *secretsapi.Client {
	return secretsapi.New(c.resourceBackend())
}

// SecretCreate stores value as a secret and returns its ID.
func (c *Client) SecretCreate(ctx context.Context, name string, value []byte, opts secret.CreateOptions) (string, error) {
	return c.secretsAPI().Create(ctx, name, value, opts)
}

// SecretRemove deletes a secret.
func (c *Client) SecretRemove(ctx context.Context, name string) error {
	return c.secretsAPI().Remove(ctx, name)
}

// SecretList returns the secrets matching the filters, without their values.
func (c *Client) SecretList(ctx context.Context, opts secret.ListOptions) ([]secret.Summary, error) {
	return c.secretsAPI().List(ctx, opts)
}

// SecretInspect returns a secret.
func (c *Client) SecretInspect(ctx context.Context, name string, opts secret.InspectOptions) (secret.Inspect, error) {
	return c.secretsAPI().Inspect(ctx, name, opts)
}

// SecretExists reports whether a secret exists.
func (c *Client) SecretExists(ctx context.Context, name string) (bool, error) {
	return c.secretsAPI().Exists(ctx, name)
}
