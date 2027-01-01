//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package web_test

import (
	"embed"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tdrn-org/go-web"
	"golang.org/x/text/language"
)

//go:embed all:testdata/messages/*
var messageFiles embed.FS

func TestMessages(t *testing.T) {
	// American English
	messages, err := web.Messages(&messageFiles, "testdata/messages", language.AmericanEnglish)
	require.NoError(t, err)
	require.Len(t, messages, 2)
	require.Equal(t, "Message 1", messages["message1"])

	// German
	messages, err = web.Messages(&messageFiles, "testdata/messages", language.German)
	require.NoError(t, err)
	require.Len(t, messages, 2)
	require.Equal(t, "Meldung 1", messages["message1"])
}
