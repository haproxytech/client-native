/*
Copyright 2019 HAProxy Technologies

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

package simple

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/haproxytech/client-native/v35/config-parser/common"
	"github.com/haproxytech/client-native/v35/config-parser/errors"
	"github.com/haproxytech/client-native/v35/config-parser/types"
)

type Number struct {
	Name        string
	data        *types.Int64C
	preComments []string // comments that appear before the actual line
}

func (s *Number) Parse(line string, parts []string, comment string) (string, error) {
	var err error
	name := strings.Fields(s.Name)
	if len(parts) < len(name)+1 {
		return "", &errors.ParseError{Parser: "Number", Line: line, Message: "Parse error"}
	}
	for i, namePart := range name {
		if parts[i] != namePart {
			return "", &errors.ParseError{Parser: s.Name, Line: line}
		}
	}
	var num int64
	if num, err = strconv.ParseInt(parts[len(name)], 10, 64); err != nil {
		return "", &errors.ParseError{Parser: "Number", Line: line, Message: err.Error()}
	}
	s.data = &types.Int64C{
		Value:   num,
		Comment: comment,
	}
	return "", nil
}

func (s *Number) Result() ([]common.ReturnResultLine, error) {
	if s.data == nil {
		return nil, errors.ErrFetch
	}

	return []common.ReturnResultLine{
		{
			Data:    fmt.Sprintf("%s %d", s.Name, s.data.Value),
			Comment: s.data.Comment,
		},
	}, nil
}
