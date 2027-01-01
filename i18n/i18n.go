//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

// Package i18n provides localization support functions for web applications.
package i18n

import (
	"context"

	"golang.org/x/text/language"
)

// LocalePath retrieves the local path from the given
// most specific locale up to the most unspecific root
// locale ([language.Und]).
func LocalePath(locale language.Tag) []language.Tag {
	path := make([]language.Tag, 0)
	currentLocale := locale
	for {
		path = append(path, currentLocale)
		if currentLocale.IsRoot() {
			break
		}
		currentLocale = currentLocale.Parent()
	}
	return path
}

// DefaultLocale gets the applications default [language.Tag].
// The list of supported languages is set via [Init]. The first
// first locale is considered the default locale.
func DefaultLocale() language.Tag {
	return GetSupportedLocales()[0]
}

// Match determines which of the supported locales is the best
// match for the given languages.
// See [language.Matcher.Match].
func Match(l ...language.Tag) language.Tag {
	supportedLocales := GetSupportedLocales()
	matcher := language.NewMatcher(supportedLocales)
	_, index, _ := matcher.Match(l...)
	return supportedLocales[index]
}

// MatchAcceptLanguage determines the best matching locale
// based on the given header.
func MatchAcceptLanguage(header []string) language.Tag {
	locale := DefaultLocale()
	for _, headerEntry := range header {
		l, _, _ := language.ParseAcceptLanguage(headerEntry)
		if len(l) > 0 {
			return Match(l...)
		}
	}
	return locale
}

type contextKey string

const localeContextKey contextKey = "locale"

// WithLocale derives a new context which is associated with the given
// locale. The associated locale can be retrieved via [Locale].
func WithLocale(ctx context.Context, locale language.Tag) context.Context {
	return context.WithValue(ctx, localeContextKey, locale)
}

// Locale retrieves the locale associated with the given context.
// If no locale is associated, the default locale is returned.
func Locale(ctx context.Context) language.Tag {
	value := ctx.Value(localeContextKey)
	if value == nil {
		return DefaultLocale()
	}
	return value.(language.Tag)
}
