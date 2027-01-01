//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

// Package svelte provides support functions for SvelteKit based
// web applications.
package svelte

import (
	"embed"
	"encoding/base64"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/tdrn-org/go-httpserver"
	"github.com/tdrn-org/go-httpserver/csp"
	"github.com/tdrn-org/go-web"
)

// Mount registers the given embedded SvelteKit web application, using the given
// path pattern and the applying the given headers.
func Mount(server web.Server, pattern string, build *embed.FS, basePath string, headers ...httpserver.Header) error {
	docs, err := resolveDocs(build, basePath)
	if err != nil {
		return err
	}
	server.Handle(pattern, httpserver.HeaderHandler(&spaHandler{docs: docs}, headers...))
	return nil
}

func resolveDocs(build *embed.FS, basePath string) (fs.ReadDirFS, error) {
	sub, err := fs.Sub(build, basePath)
	if err != nil {
		return nil, fmt.Errorf("unexpected web build structure (cause: %w)", err)
	}
	docs, ok := sub.(fs.ReadDirFS)
	if !ok {
		return nil, fmt.Errorf("unexpected web build structure (cause: %T does not implement fs.ReadDirFS)", sub)
	}
	return docs, nil
}

// FavIcon retrieves the favicon (favorite icon) from the given embedded
// SvelteKit web application. The returned icon is Base64 encoded. An empty
// string is returned, if the favicon cannot be retrieved.
func FavIcon(build *embed.FS, basePath string) string {
	docs, err := resolveDocs(build, basePath)
	if err != nil {
		return ""
	}
	file, err := docs.Open("favicon.png")
	if err != nil {
		return ""
	}
	defer file.Close()
	icon, err := io.ReadAll(file)
	if err != nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(icon)
}

// DefaultContentSecurityPolicy creates a default [csp.ContentSecurityPolicy]
// for the given embedded SvelteKit web application. This function invokes
// [web.DefaultContentSecurityPolicy] to create a default policy and also
// adds the hashes for the web application files.
func DefaultContentSecurityPolicy(build *embed.FS, basePath string, alg csp.HashAlg) (*csp.ContentSecurityPolicy, error) {
	docs, err := resolveDocs(build, basePath)
	if err != nil {
		return nil, err
	}
	contentSecurityPolicy := web.DefaultContentSecurityPolicy()
	err = contentSecurityPolicy.AddHashes(alg, docs)
	if err != nil {
		return nil, err
	}
	return contentSecurityPolicy, nil
}

// immutablePrefix marks the build artifacts emitted with a content hash in their name.
const immutablePrefix string = "/_app/immutable/"

// CacheControl creates Cache-Control handler applying the given
// Cache-Control handler for immutable files of a SvelteKit web
// application.
func CacheControl(header string) httpserver.Header {
	match := func(r *http.Request) bool {
		return strings.HasPrefix(r.URL.Path, immutablePrefix)
	}
	return web.CacheControl(match, header)
}

// indexDocument is served for the site root.
const indexDocument string = "index.html"

// fallbackDocument is the SPA shell emitted by the static adapter. It is served for
// client side routes which are not prerendered (see svelte.config.js).
const fallbackDocument string = "index.html"

const assetPathPrefix string = "/_app/"

type spaHandler struct {
	docs fs.ReadDirFS
}

func (h *spaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	// Canonicalize the request path (e.g. /login/ -> /login), as the build is generated
	// without trailing slashes, so that every route has exactly one URL.
	urlPath := path.Clean("/" + r.URL.Path)
	if urlPath != r.URL.Path {
		redirect := *r.URL
		redirect.Path = urlPath
		http.Redirect(w, r, redirect.RequestURI(), http.StatusMovedPermanently)
		return
	}
	document, found := h.resolve(urlPath)
	if !found {
		if !isClientRoute(urlPath) {
			http.NotFound(w, r)
			return
		}
		document = fallbackDocument
	}
	http.ServeFileFS(w, r, h.docs, document)
}

// resolve maps a canonical request path to a document of the build, following the
// lookup order of a static site host: the path itself, the prerendered document for
// that route and finally the route's directory index.
func (h *spaHandler) resolve(urlPath string) (string, bool) {
	name := strings.TrimPrefix(urlPath, "/")
	if name == "" {
		return indexDocument, true
	}
	if !fs.ValidPath(name) {
		return "", false
	}
	for _, candidate := range []string{name, name + ".html", path.Join(name, indexDocument)} {
		info, err := fs.Stat(h.docs, candidate)
		if err == nil && info.Mode().IsRegular() {
			return candidate, true
		}
	}
	return "", false
}

// isClientRoute checks whether the requested path may denote a client side route. Asset
// like paths are excluded to avoid responding with the SPA shell (and hence the wrong
// content type) for a missing asset.
func isClientRoute(urlPath string) bool {
	return !strings.HasPrefix(urlPath, assetPathPrefix) && path.Ext(urlPath) == ""
}
