//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package i18n_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tdrn-org/go-web/i18n"
	"golang.org/x/text/language"
)

func TestLocalePath(t *testing.T) {
	path := i18n.LocalePath(language.AmericanEnglish)
	require.Len(t, path, 3)
}

func TestDefaultLocale(t *testing.T) {
	// Without any initialization, the default is "en"
	require.Equal(t, language.English, i18n.DefaultLocale())

	// As soon as initialized the default switch to the first supported locale
	i18n.Init([]language.Tag{language.AmericanEnglish, language.English})
	require.Equal(t, language.AmericanEnglish, i18n.DefaultLocale())
}

func TestMatch(t *testing.T) {
	i18n.Init([]language.Tag{language.English, language.AmericanEnglish})
	require.Equal(t, language.AmericanEnglish, i18n.Match(language.BritishEnglish, language.AmericanEnglish, language.English))
}

func TestContextLocale(t *testing.T) {
	require.Equal(t, language.English, i18n.Locale(t.Context()))
	ctx := i18n.WithLocale(t.Context(), language.AmericanEnglish)
	require.Equal(t, language.AmericanEnglish, i18n.Locale(ctx))
}
