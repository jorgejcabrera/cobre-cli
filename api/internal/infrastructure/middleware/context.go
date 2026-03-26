package middleware

import (
	"context"
	"net/http"
)

type errKey struct{}

type errHolder struct{ err error }

// Error stores an error in the request context to be handled by Catch.
// Equivalent to gin's c.Error(err).
func Error(r *http.Request, err error) {
	if h, ok := r.Context().Value(errKey{}).(*errHolder); ok {
		h.err = err
	}
}

func injectErrHolder(r *http.Request) (*errHolder, *http.Request) {
	holder := &errHolder{}
	return holder, r.WithContext(context.WithValue(r.Context(), errKey{}, holder))
}
