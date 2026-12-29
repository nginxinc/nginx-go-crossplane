/**
 * Copyright (c) F5, Inc.
 *
 * This source code is licensed under the Apache License, Version 2.0 license found in the
 * LICENSE file in the root directory of this source tree.
 */

package crossplane

import (
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCustomMapParameters(t *testing.T) {
	t.Parallel()

	const config = "mld { a 1; switch; include file; }"
	options := &ParseOptions{
		Open: func(string) (io.ReadCloser, error) {
			return io.NopCloser(strings.NewReader(config)), nil
		},
		DirectiveSources: []MatchFunc{func(name string) ([]uint, bool) {
			return []uint{ngxMainConf | ngxConfBlock | ngxConfNoArgs}, name == "mld"
		}},
		ErrorOnUnknownDirectives: true,
		MapParameterMasks: map[string]func(string) uint{
			"mld": func(name string) uint {
				if name == "switch" {
					return ngxConfNoArgs
				}
				return ngxConfTake1
			},
		},
	}
	payload, err := Parse("nginx.conf", options)
	require.NoError(t, err)
	require.Empty(t, payload.Errors)
	require.Len(t, payload.Config, 1)
	body := payload.Config[0].Parsed[0].Block
	require.Len(t, body, 3)
	for _, parameter := range body {
		require.True(t, parameter.IsMapBlockParameter)
	}
	require.Equal(t, []string{"1"}, body[0].Args)
	require.Empty(t, body[1].Args)
	require.Equal(t, "include", body[2].Directive)

	// Rules registered for one parse must not leak into another.
	options.MapParameterMasks = nil
	options.StopParsingOnError = true
	_, err = Parse("nginx.conf", options)
	require.ErrorContains(t, err, `unknown directive "a"`)
}

func TestCustomMapParameterErrors(t *testing.T) {
	t.Parallel()

	options := &ParseOptions{
		Open: func(string) (io.ReadCloser, error) {
			return io.NopCloser(strings.NewReader("mld { a; b { c 1; } d 2; }")), nil
		},
		MapParameterMasks: map[string]func(string) uint{
			"mld": func(string) uint { return ngxConfTake1 },
		},
	}
	payload, err := Parse("nginx.conf", options)
	require.NoError(t, err)
	require.Len(t, payload.Errors, 2)
	require.ErrorContains(t, payload.Errors[0].Error, "invalid number of parameters")
	require.ErrorContains(t, payload.Errors[1].Error, `unexpected "{"`)
	body := payload.Config[0].Parsed[0].Block
	require.Len(t, body, 1)
	require.Equal(t, "d", body[0].Directive)
	require.True(t, body[0].IsMapBlockParameter)

	options.StopParsingOnError = true
	_, err = Parse("nginx.conf", options)
	var parseErr *ParseError
	require.ErrorAs(t, err, &parseErr)
	require.Equal(t, "mld", parseErr.BlockCtx)
}
