package htmx

import "go.laravel.com/web"

const requestHeader = "HX-Request"

// Request reports whether r is an HTMX request.
func Request(r *web.Request) bool {
	return r.Header.Get(requestHeader) != ""
}
