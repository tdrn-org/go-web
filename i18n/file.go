//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package i18n

import (
	"strings"

	"golang.org/x/text/language"
)

// FileNames generates the possible localized file names in descending order
// of specificity.
func FileNames(name string, locale language.Tag) []string {
	localePath := LocalePath(locale)
	names := make([]string, 0, len(localePath))
	prefix := ""
	suffix := name
	split := strings.LastIndex(name, ".")
	if split > 0 {
		prefix = name[:split] + "_"
		suffix = name[split:]
	}
	for _, l := range localePath {
		if l != language.Und {
			names = append(names, prefix+l.String()+suffix)
		} else {
			names = append(names, name)
		}
	}
	return names
}
