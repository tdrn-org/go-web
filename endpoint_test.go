//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package web_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tdrn-org/go-web"
)

func TestDecodeQueryParams(t *testing.T) {
	r, err := http.NewRequest(http.MethodGet, "http://localhost?s=String&b=True", nil)
	require.NoError(t, err)

	params := []web.QueryParam{
		{
			Key:     "s",
			Decoder: web.DecodeString,
		},
		{
			Key:     "b",
			Decoder: web.DecodeBool,
		},
	}
	decoded, err := web.DecodeQueryParams(r, params...)
	require.NoError(t, err)
	require.Len(t, decoded, 2)
	for _, decodedParam := range decoded {
		switch decodedParam.ParamKey() {
		case "s":
			value, err := web.TypedQueryParam[string](decodedParam)
			require.NoError(t, err)
			require.Equal(t, "String", value)
		case "b":
			value, err := web.TypedQueryParam[bool](decodedParam)
			require.NoError(t, err)
			require.Equal(t, true, value)
		}
	}
}
