//
// Copyright (C) 2026 Holger de Carne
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
	localeFull := locale.String()
	localeBase, _ := locale.Base()
	split := strings.LastIndex(name, ".")
	if split <= 0 {
		return uniqueFileNames(
			localeFull+name,
			localeBase.String()+name,
			name)
	}
	prefix := name[:split]
	suffix := name[split:]
	return uniqueFileNames(
		prefix+"_"+localeFull+suffix,
		prefix+"_"+localeBase.String()+suffix,
		name)
}

func uniqueFileNames(names ...string) []string {
	last := ""
	unique := make([]string, 0, len(names))
	for _, name := range names {
		if name == last {
			continue
		}
		unique = append(unique, name)
		last = name
	}
	return unique
}
