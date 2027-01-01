//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

// Package web provides utility types and functions to host web
// applications of differents types within a Go backend.
package web

import (
	"net/http"
	"net/url"
)

// Server interface defines the necessary functions to query
// runtime information as well registering http handlers within
// the http server running a web application.
type Server interface {
	// BaseURL gets the base URL handled by the http server.
	BaseURL() *url.URL
	// Handle registers a handler for the given pattern.
	// See [http.ServeMux.Handle].
	Handle(pattern string, handler http.Handler)
	// Handle registers a handler function for the given pattern.
	// See [http.ServeMux.HandleFunc].
	HandleFunc(pattern string, handler http.HandlerFunc)
}
