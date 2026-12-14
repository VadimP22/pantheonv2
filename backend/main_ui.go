//go:build ui

package main

import (
	"net/http"

	"backend/internal/webui"
)

func wrapHandler(h http.Handler) http.Handler {
	return webui.NewUIHandler(h, webui.Dist)
}
