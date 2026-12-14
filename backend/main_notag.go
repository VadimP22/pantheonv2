//go:build !ui

package main

import "net/http"

func wrapHandler(h http.Handler) http.Handler { return h }
