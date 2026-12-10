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

package parsers

import (
	"github.com/haproxytech/client-native/v35/config-parser/common"
	"github.com/haproxytech/client-native/v35/config-parser/errors"
	"github.com/haproxytech/client-native/v35/config-parser/types"
)

// DecompressionModeReq is "decompression mode-req { none | auto | always }"
type DecompressionModeReq struct {
	data        *types.StringC
	preComments []string // comments that appear before the actual line
}

func (d *DecompressionModeReq) Parse(line string, parts []string, comment string) (string, error) {
	if len(parts) != 3 {
		return "", &errors.ParseError{Parser: "DecompressionModeReq", Line: line, Message: "Parse error"}
	}
	d.data = &types.StringC{
		Value:   parts[2],
		Comment: comment,
	}
	return "", nil
}

func (d *DecompressionModeReq) Result() ([]common.ReturnResultLine, error) {
	if d.data == nil || d.data.Value == "" {
		return nil, errors.ErrFetch
	}
	return []common.ReturnResultLine{
		{
			Data:    "decompression mode-req " + d.data.Value,
			Comment: d.data.Comment,
		},
	}, nil
}
