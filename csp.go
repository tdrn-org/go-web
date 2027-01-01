//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package web

import (
	"github.com/tdrn-org/go-httpserver/csp"
)

// CSPPolicyNone Policy 'none'.
const CSPPolicyNone string = "'none'"

// CSPPolicySelf Policy 'self'.
const CSPPolicySelf string = "'self'"

// CSPPolicyUnsafeInline Policy ”unsafe-inline”.
const CSPPolicyUnsafeInline string = "'unsafe-inline'"

// CSPDataSrc Src ”data:”.
const CSPDataSrc string = "data:"

// DefaultContentSecurityPolicy creates a default [csp.ContentSecurityPolicy].
func DefaultContentSecurityPolicy() *csp.ContentSecurityPolicy {
	return &csp.ContentSecurityPolicy{
		BaseUri:       []string{CSPPolicySelf},
		FormAction:    []string{CSPPolicySelf},
		FrameAncestor: []string{CSPPolicyNone},
		DefaultSrc:    []string{CSPPolicyNone},
		ConnectSrc:    []string{CSPPolicySelf},
		ScriptSrc:     []string{CSPPolicySelf},
		StyleSrc:      []string{CSPPolicySelf},
		ImgSrc:        []string{CSPPolicySelf},
	}
}
