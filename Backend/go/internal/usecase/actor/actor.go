// Package actor carries facts about the caller of a request that use cases
// need for authorization, set once by the authentication middleware.
package actor

import "context"

type systemAdminKey struct{}

// WithSystemAdmin marks the request as made by a global system administrator.
// A system administrator may work in any province without a provincial
// assignment (the province comes from the session).
func WithSystemAdmin(ctx context.Context) context.Context {
	return context.WithValue(ctx, systemAdminKey{}, true)
}

// IsSystemAdmin reports whether the request was made by a global system administrator.
func IsSystemAdmin(ctx context.Context) bool {
	isAdmin, _ := ctx.Value(systemAdminKey{}).(bool)
	return isAdmin
}
