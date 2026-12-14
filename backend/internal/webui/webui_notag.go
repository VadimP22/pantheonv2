//go:build !ui

package webui

import (
	"embed"
	"net/http"
)

func NewUIHandler(api http.Handler, _ embed.FS) http.Handler {
	return api
}
