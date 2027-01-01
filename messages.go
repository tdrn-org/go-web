//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package web

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"

	"github.com/tdrn-org/go-web/i18n"
	"golang.org/x/text/language"
)

// MessageMap defines a set of localized messages.
type MessageMap map[string]string

// Messages loads the [MessageMap] for the given local from the given
// embedded message files.
func Messages(messages *embed.FS, basePath string, locale language.Tag) (MessageMap, error) {
	files, err := resolveMessageFiles(messages, basePath)
	if err != nil {
		return nil, err
	}
	fileNames := i18n.FileNames(".json", locale)
	for _, fileName := range fileNames {
		file, err := files.Open(fileName)
		if err != nil {
			continue
		}
		defer file.Close()
		var messages MessageMap
		err = json.NewDecoder(file).Decode(&messages)
		if err != nil {
			return nil, fmt.Errorf("failed to decode message file '%s' (cause: %w)", fileName, err)
		}
		return messages, nil
	}
	return nil, fmt.Errorf("failed to determine message file for locale: %q", locale.String())
}

func resolveMessageFiles(messages *embed.FS, basePath string) (fs.ReadDirFS, error) {
	sub, err := fs.Sub(messages, basePath)
	if err != nil {
		return nil, fmt.Errorf("unexpected messages structure (cause: %w)", err)
	}
	files, ok := sub.(fs.ReadDirFS)
	if !ok {
		return nil, fmt.Errorf("unexpected messages structure (cause: %T does not implement fs.ReadDirFS)", sub)
	}
	return files, nil
}
