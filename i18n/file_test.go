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

func TestFileNames(t *testing.T) {
	rawName := "test.txt"

	// English file names
	names := i18n.FileNames(rawName, language.AmericanEnglish)
	require.Equal(t, []string{"test_en-US.txt", "test_en.txt", rawName}, names)

	// German file name
	names = i18n.FileNames(rawName, language.German)
	require.Equal(t, []string{"test_de.txt", rawName}, names)
}
