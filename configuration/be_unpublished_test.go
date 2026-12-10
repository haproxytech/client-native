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

	parser "github.com/haproxytech/client-native/v35/config-parser"
	parser_options "github.com/haproxytech/client-native/v35/config-parser/options"
	"github.com/haproxytech/client-native/v35/models"
	"github.com/stretchr/testify/require"
)

func TestBackendBeUnpublished(t *testing.T) {
	config := "defaults d\n\nfrontend fe\n\nbackend be\n  be-unpublished\n\nbackend other\n  mode http\n\nlisten l\n  be-unpublished\n"
	p, err := parser.New(parser_options.String(config))
	require.NoError(t, err)
	// the parser keeps the keyword in backend and listen sections
	assertConfigLineCount(t, p.String(), "be-unpublished", 2)

	backend := &models.BackendBase{}
	require.NoError(t, ParseSection(backend, parser.Backends, "be", p))
	require.True(t, backend.BeUnpublished)

	other := &models.BackendBase{}
	require.NoError(t, ParseSection(other, parser.Backends, "other", p))
	require.False(t, other.BeUnpublished)

	require.NoError(t, CreateEditSection(&models.BackendBase{Name: "other", Mode: "http", BeUnpublished: true}, parser.Backends, "other", p, nil))
	assertConfigLineCount(t, p.String(), "be-unpublished", 3)

	require.NoError(t, CreateEditSection(&models.BackendBase{Name: "be"}, parser.Backends, "be", p, nil))
	assertConfigLineCount(t, p.String(), "be-unpublished", 2)
	backend = &models.BackendBase{}
	require.NoError(t, ParseSection(backend, parser.Backends, "be", p))
	require.False(t, backend.BeUnpublished)

	// HAProxy refuses the keyword in frontend and defaults sections
	require.True(t, p.HasParser(parser.Backends, "be-unpublished"))
	require.False(t, p.HasParser(parser.Frontends, "be-unpublished"))
	require.False(t, p.HasParser(parser.Defaults, "be-unpublished"))
}
