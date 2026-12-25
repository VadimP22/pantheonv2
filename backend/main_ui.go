//go:build ui

package main

import (
	"net/http"

	"backend/internal/webui"
	"backend/middleware/security"
)

func wrapHandler(h http.Handler) http.Handler {
	return security.New(webui.NewUIHandler(h, webui.Dist))
}
