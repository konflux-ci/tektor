// Package resolution defines the trust policy shared by Tekton and PaC resolvers.
package resolution

import (
	"context"
	"errors"
)

type remoteResolversKey struct{}

// ErrRemoteResolversDisabled indicates that a reference needs explicit permission to fetch.
var ErrRemoteResolversDisabled = errors.New("remote resolvers are disabled; use --allow-remote-resolvers only with trusted input")

// WithRemoteResolvers explicitly permits fetching resources referenced by the input.
// This may use the process's network access and configured credentials.
func WithRemoteResolvers(ctx context.Context) context.Context {
	return context.WithValue(ctx, remoteResolversKey{}, true)
}

// RemoteResolversAllowed reports whether remote resolution was explicitly enabled.
// The default is false, including for callers that bypass the CLI.
func RemoteResolversAllowed(ctx context.Context) bool {
	allowed, _ := ctx.Value(remoteResolversKey{}).(bool)
	return allowed
}
