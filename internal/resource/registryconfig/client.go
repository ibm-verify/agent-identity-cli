package registryconfig

import (
	"context"
	"net/http"

	"github.com/ibm-verify/agent-identity-cli/internal/client/platform"
	"github.com/ibm-verify/agent-identity-cli/internal/resource"
)

// singular names the resource in messages.
const singular = "registry-config"

// authorize constructs a ClientWithResponses that sends the connection's bearer token.
func authorize(ctx context.Context, c resource.Conn) (*platform.ClientWithResponses, error) {
	d, err := c.Doer()
	if err != nil {
		return nil, err
	}
	return platform.NewClientWithResponses(c.Server, platform.WithHTTPClient(d))
}

// parseError translates a failed response to a CLI resource error. The one
// object has no ID, so a 404 means it has not been set.
func parseError(statusCode int, body []byte, apiErr *platform.Error) error {
	if statusCode == http.StatusNotFound {
		return resource.NotSet(singular)
	}
	return resource.ParseError(statusCode, body, (*resource.APIError)(apiErr), singular, "")
}

// get retrieves the registry configuration. The id is empty: there is only one.
func get(ctx context.Context, c resource.Conn, _ string) (*platform.RegistryConfig, error) {
	client, err := authorize(ctx, c)
	if err != nil {
		return nil, err
	}
	resp, err := client.GetRegistryConfigWithResponse(ctx)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode() != http.StatusOK || resp.JSON200 == nil {
		return nil, parseError(resp.StatusCode(), resp.Body, resource.FirstError(resp.JSON403, resp.JSON404, resp.JSON500))
	}
	return resp.JSON200, nil
}

// create stores the registry configuration and returns it as stored. The server
// answers 409 when one exists already, which is shown as received.
func create(ctx context.Context, c resource.Conn, v *platform.RegistryConfig) (*platform.RegistryConfig, error) {
	client, err := authorize(ctx, c)
	if err != nil {
		return nil, err
	}
	resp, err := client.CreateRegistryConfigWithResponse(ctx, *v)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode() != http.StatusCreated || resp.JSON201 == nil {
		return nil, parseError(resp.StatusCode(), resp.Body, resource.FirstError(resp.JSON400, resp.JSON403, resp.JSON409, resp.JSON415, resp.JSON500))
	}
	return resp.JSON201, nil
}

// replace fully replaces the registry configuration, or creates it if none is
// stored, and returns it as stored.
func replace(ctx context.Context, c resource.Conn, _ string, v *platform.RegistryConfig) (*platform.RegistryConfig, error) {
	client, err := authorize(ctx, c)
	if err != nil {
		return nil, err
	}
	resp, err := client.ReplaceRegistryConfigWithResponse(ctx, *v)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode() != http.StatusOK || resp.JSON200 == nil {
		return nil, parseError(resp.StatusCode(), resp.Body, resource.FirstError(resp.JSON400, resp.JSON403, resp.JSON415, resp.JSON500))
	}
	return resp.JSON200, nil
}

// remove deletes the registry configuration. Agent owners are then no longer validated.
func remove(ctx context.Context, c resource.Conn, _ string) error {
	client, err := authorize(ctx, c)
	if err != nil {
		return err
	}
	resp, err := client.DeleteRegistryConfigWithResponse(ctx)
	if err != nil {
		return err
	}
	if resp.StatusCode() != http.StatusNoContent {
		return parseError(resp.StatusCode(), resp.Body, resource.FirstError(resp.JSON403, resp.JSON404, resp.JSON500))
	}
	return nil
}
