/*
Copyright 2026 HAProxy Technologies

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package parser

import (
	"github.com/haproxytech/client-native/v35/config-parser/params"
	"github.com/haproxytech/client-native/v35/config-parser/types"
)

// ServerOrigins returns the from origin of every server, default-server and
// server-template line in data, in line order. Parsed lines carry at most
// one from; several on a hand-built line are all returned.
func ServerOrigins(data any) []string {
	switch lines := data.(type) {
	case []types.Server:
		return lineOrigins(lines, func(l types.Server) []params.ServerOption { return l.Params })
	case []types.DefaultServer:
		return lineOrigins(lines, func(l types.DefaultServer) []params.ServerOption { return l.Params })
	case []types.ServerTemplate:
		return lineOrigins(lines, func(l types.ServerTemplate) []params.ServerOption { return l.Params })
	}
	return nil
}

// lineOrigins returns the from origin of each line's options.
func lineOrigins[T any](lines []T, options func(T) []params.ServerOption) []string {
	var origins []string
	for _, line := range lines {
		for _, option := range options(line) {
			if value, ok := option.(*params.ServerOptionValue); ok && value.Name == "from" {
				origins = append(origins, value.Value)
			}
		}
	}
	return origins
}
