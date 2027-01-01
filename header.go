//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package web

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/tdrn-org/go-httpserver"
)

// HeaderKeyCacheControl Header "Cache-Control"
const HeaderKeyCacheControl string = "Cache-Control"

// HeaderKeyStrictTransportSecurity Header "Strict-Transport-Security"
const HeaderKeyStrictTransportSecurity string = "Strict-Transport-Security"

// HeaderKeyReferrerPolicy Header "Referrer-Policy"
const HeaderKeyReferrerPolicy string = "Referrer-Policy"

// HeaderKeyPermissionsPolicy Header "Permissions-Policy"
const HeaderKeyPermissionsPolicy string = "Permissions-Policy"

// HeaderKeyXContentTypeOptions Header "X-Content-Type-Options"
const HeaderKeyXContentTypeOptions string = "X-Content-Type-Options"

// HeaderKeyXFrameOptions Header "X-Frame-Options"
const HeaderKeyXFrameOptions string = "X-Frame-Options"

// HeaderMap defines a map of http headers usually initialized
// from a file resource and then modified according to the
// application's need. By invoking [HeaderMap.Headers] the
// map can be converted to a servable [httpserver.Header] array.
type HeaderMap map[string][]string

// LoadHeaderMap loads a header map from the given JSON encoded [HeaderMap].
func LoadHeaderMap(data []byte) (HeaderMap, error) {
	var hm HeaderMap
	err := json.Unmarshal(data, &hm)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal header table (cause: %w)", err)
	}
	return hm, nil
}

// Headers generates the [httpserver.Header] array representing
// this header map.
func (hm HeaderMap) Headers() []httpserver.Header {
	headers := make([]httpserver.Header, 0, 2*len(hm))
	for key, values := range hm {
		for _, value := range values {
			headers = append(headers, httpserver.StaticHeader(key, value))
		}
	}
	return headers
}

//go:embed default_headers.json
var defaultHeadersFile []byte

var defaultHeaderMap HeaderMap = func() HeaderMap {
	hm, err := LoadHeaderMap(defaultHeadersFile)
	if err != nil {
		panic(err)
	}
	return hm
}()

// DefaultHeaderMap gets the default static headers.
func DefaultHeaderMap() HeaderMap {
	return defaultHeaderMap
}

// DefaultCacheControlHeader defines the default cache control header.
const DefaultCacheControlHeader string = "public, max-age=31536000, immutable"

// CacheControl creates a [httpserver.Header] for adding the given cache-control
// header based on the given match function.
func CacheControl(match func(*http.Request) bool, header string) httpserver.Header {
	return httpserver.HeaderFunc(func(w http.ResponseWriter, r *http.Request) {
		if match(r) {
			w.Header().Set(HeaderKeyCacheControl, header)
			return
		}
		w.Header().Set(HeaderKeyCacheControl, "no-cache")
	})
}

// HeadersBuilder is used to build up a [httpserver.Header] collection
// during http server setup.
type HeadersBuilder struct {
	headers []httpserver.Header
}

// NewCustomHeaders creates an empty builder instance.
func NewCustomHeaders() *HeadersBuilder {
	return &HeadersBuilder{headers: make([]httpserver.Header, 0)}
}

// NewDefaultHeaders creates a build instance already populated
// with the headers returned by [DefaultHeaderMap].
func NewDefaultHeaders() *HeadersBuilder {
	return NewCustomHeaders().Add(DefaultHeaderMap().Headers()...)
}

// Add adds the given [httpserver.Header].
func (b *HeadersBuilder) Add(headers ...httpserver.Header) *HeadersBuilder {
	b.headers = append(b.headers, headers...)
	return b
}

// Headers gets the [httpserver.Header] array collected
// so far.
func (b *HeadersBuilder) Headers() []httpserver.Header {
	return b.headers
}
