package main

import "context"

type contextKey int

const userKey contextKey = iota

// withUser returns a new context carrying u.
func withUser(ctx context.Context, u *User) context.Context {
	return context.WithValue(ctx, userKey, u)
}

// userFromContext retrieves the authenticated User stored by requireAuth.
// Panics if called outside an authenticated handler (programming error).
func userFromContext(ctx context.Context) *User {
	u, ok := ctx.Value(userKey).(*User)
	if !ok || u == nil {
		panic("userFromContext called on unauthenticated request")
	}
	return u
}
