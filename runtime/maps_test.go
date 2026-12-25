// Copyright 2026 HAProxy Technologies
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package runtime

import (
	"strings"
	"testing"

	"github.com/haproxytech/client-native/v35/models"
	"github.com/stretchr/testify/require"
)

func TestParseMapEntriesFromFileLongLine(t *testing.T) {
	long := strings.Repeat("x", 70000)
	entries := parseMapEntriesFromFile(strings.NewReader("a 1\nb "+long+"\nc 3\n"), false)
	require.Len(t, entries, 3)
	require.True(t, entries[1].Value == long, "long value changed")
	require.Equal(t, &models.MapEntry{Key: "c", Value: "3"}, entries[2])
}
