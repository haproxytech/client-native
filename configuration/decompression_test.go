// Copyright 2026 HAProxy Technologies
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package configuration

import (
	"testing"

	"github.com/go-openapi/strfmt"
	parser "github.com/haproxytech/client-native/v35/config-parser"
	parser_options "github.com/haproxytech/client-native/v35/config-parser/options"
	"github.com/haproxytech/client-native/v35/models"
	"github.com/stretchr/testify/require"
)

const decompressionConfig = `defaults d
  decompression algo-req gzip deflate
  decompression algo-res gzip
  decompression mode-req auto
  decompression mode-res always

frontend fe from d
  decompression algo-req raw-deflate
  decompression mode-req always
  filter decomp-req

backend be from d
  decompression algo-res deflate gzip
  decompression mode-res none
  filter decomp-res
`

func TestDecompressionParse(t *testing.T) {
	p, err := parser.New(parser_options.String(decompressionConfig))
	require.NoError(t, err)

	defaults := &models.DefaultsBase{}
	require.NoError(t, ParseSection(defaults, parser.Defaults, "d", p))
	require.Equal(t, &models.Decompression{
		AlgosReq: []string{"gzip", "deflate"},
		AlgosRes: []string{"gzip"},
		ModeReq:  "auto",
		ModeRes:  "always",
	}, defaults.Decompression)
	require.NoError(t, defaults.Decompression.Validate(strfmt.Default))

	frontend := &models.FrontendBase{}
	require.NoError(t, ParseSection(frontend, parser.Frontends, "fe", p))
	require.Equal(t, &models.Decompression{AlgosReq: []string{"raw-deflate"}, ModeReq: "always"}, frontend.Decompression)

	backend := &models.BackendBase{}
	require.NoError(t, ParseSection(backend, parser.Backends, "be", p))
	require.Equal(t, &models.Decompression{AlgosRes: []string{"deflate", "gzip"}, ModeRes: "none"}, backend.Decompression)

	filters, err := ParseFilters(FrontendParentName, "fe", p)
	require.NoError(t, err)
	require.Len(t, filters, 1)
	require.Equal(t, models.FilterTypeDecompDashReq, filters[0].Type)
	require.Equal(t, "filter decomp-req", SerializeFilter(*filters[0], nil).Result().Data)

	filters, err = ParseFilters(BackendParentName, "be", p)
	require.NoError(t, err)
	require.Len(t, filters, 1)
	require.Equal(t, models.FilterTypeDecompDashRes, filters[0].Type)
	require.Equal(t, "filter decomp-res", SerializeFilter(*filters[0], nil).Result().Data)

	// a section without the keywords has no decompression object
	p, err = parser.New(parser_options.String("backend be\n  mode http\n"))
	require.NoError(t, err)
	backend = &models.BackendBase{}
	require.NoError(t, ParseSection(backend, parser.Backends, "be", p))
	require.Nil(t, backend.Decompression)
}

func TestDecompressionSerialize(t *testing.T) {
	p, err := parser.New(parser_options.String("defaults d\n\nfrontend fe\n\nbackend be\n"))
	require.NoError(t, err)

	all := &models.Decompression{
		AlgosReq: []string{"gzip", "deflate"},
		AlgosRes: []string{"uslz-auto"},
		ModeReq:  "auto",
		ModeRes:  "always",
	}
	require.NoError(t, CreateEditSection(&models.DefaultsBase{Name: "d", Decompression: all}, parser.Defaults, "d", p, nil))
	assertConfigLineCount(t, p.String(), "decompression algo-req gzip deflate", 1)
	assertConfigLineCount(t, p.String(), "decompression algo-res uslz-auto", 1)
	assertConfigLineCount(t, p.String(), "decompression mode-req auto", 1)
	assertConfigLineCount(t, p.String(), "decompression mode-res always", 1)

	// an emptied field removes its line, and no object removes them all
	require.NoError(t, CreateEditSection(&models.DefaultsBase{Name: "d", Decompression: &models.Decompression{ModeRes: "auto"}}, parser.Defaults, "d", p, nil))
	assertConfigLineCount(t, p.String(), "decompression mode-res auto", 1)
	assertConfigLineCount(t, p.String(), "decompression algo-req gzip deflate", 0)
	assertConfigLineCount(t, p.String(), "decompression algo-res uslz-auto", 0)
	assertConfigLineCount(t, p.String(), "decompression mode-req auto", 0)
	require.NoError(t, CreateEditSection(&models.DefaultsBase{Name: "d"}, parser.Defaults, "d", p, nil))
	require.NotContains(t, p.String(), "decompression")

	request := &models.Decompression{AlgosReq: []string{"gzip"}, ModeReq: "always"}
	response := &models.Decompression{AlgosRes: []string{"deflate"}, ModeRes: "auto"}
	require.NoError(t, CreateEditSection(&models.FrontendBase{Name: "fe", Decompression: request}, parser.Frontends, "fe", p, nil))
	require.NoError(t, CreateEditSection(&models.BackendBase{Name: "be", Decompression: response}, parser.Backends, "be", p, nil))
	assertConfigLineCount(t, p.String(), "decompression algo-req gzip", 1)
	assertConfigLineCount(t, p.String(), "decompression mode-req always", 1)
	assertConfigLineCount(t, p.String(), "decompression algo-res deflate", 1)
	assertConfigLineCount(t, p.String(), "decompression mode-res auto", 1)
}

// TestDecompressionWrongDirection refuses the settings HAProxy rejects: the
// response ones in a frontend and the request ones in a backend.
func TestDecompressionWrongDirection(t *testing.T) {
	p, err := parser.New(parser_options.String("frontend fe\n\nbackend be\n"))
	require.NoError(t, err)

	for _, d := range []*models.Decompression{{AlgosRes: []string{"gzip"}}, {ModeRes: "auto"}} {
		err = CreateEditSection(&models.FrontendBase{Name: "fe", Decompression: d}, parser.Frontends, "fe", p, nil)
		require.ErrorContains(t, err, "is not allowed in a frontend section")
	}
	for _, d := range []*models.Decompression{{AlgosReq: []string{"gzip"}}, {ModeReq: "auto"}} {
		err = CreateEditSection(&models.BackendBase{Name: "be", Decompression: d}, parser.Backends, "be", p, nil)
		require.ErrorContains(t, err, "is not allowed in a backend section")
	}
	require.NotContains(t, p.String(), "decompression")

	invalid := &models.Decompression{AlgosReq: []string{"identity"}}
	require.Error(t, invalid.Validate(strfmt.Default))
	invalid = &models.Decompression{ModeRes: "sometimes"}
	require.Error(t, invalid.Validate(strfmt.Default))
}
