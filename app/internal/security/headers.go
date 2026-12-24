// Package security sets the headers every page needs.
package security

import "go.laravel.com/web"

const policy = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; object-src 'none'; " +
	"base-uri 'self'; form-action 'self'; frame-ancestors 'none'"

// Headers keeps private pages out of every cache. Strict adds the rules that would block the development server.
type Headers struct{ Strict bool }

func (h Headers) Handle(r *web.Request, next web.Next) *web.Response {
	response := next(r).
		WithHeader("Cache-Control", "no-store").
		WithHeader("Referrer-Policy", "same-origin").
		WithHeader("X-Frame-Options", "DENY").
		WithHeader("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=()")
	if h.Strict {
		response = response.WithHeader("Content-Security-Policy", policy)
	}
	if r.IsSecure() {
		response = response.WithHeader("Strict-Transport-Security", "max-age=31536000")
	}
	return response
}
