//
// Copyright (C) 2026 Holger de Carne
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package web_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tdrn-org/go-web"
)

func TestDefaultHeaderTable(t *testing.T) {
	table := web.DefaultHeaderMap()
	require.Len(t, table, 5)
}
