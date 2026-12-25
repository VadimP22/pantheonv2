//go:build !ui

package main

import (
	"net/http"

	"backend/middleware/security"
)

func wrapHandler(h http.Handler) http.Handler { return security.New(h) }
