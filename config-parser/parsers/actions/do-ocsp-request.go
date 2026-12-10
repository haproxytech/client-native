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

package actions

import (
	stderrors "errors"
	"strings"

	"github.com/haproxytech/client-native/v35/config-parser/common"
	"github.com/haproxytech/client-native/v35/config-parser/errors"
	"github.com/haproxytech/client-native/v35/config-parser/types"
)

// DoOCSPRequest is do-ocsp-request status-var <varname> [ reason-var <varname> ]
type DoOCSPRequest struct {
	StatusVar string
	ReasonVar string
	Cond      string
	CondTest  string
	Comment   string
}

func (f *DoOCSPRequest) Parse(parts []string, parserType types.ParserType, comment string) error {
	if comment != "" {
		f.Comment = comment
	}
	index := 2
	if parserType == types.TCP {
		index = 3
	}
	if len(parts) < index {
		return stderrors.New("not enough params")
	}
	command, condition := common.SplitRequest(parts[index:])
	// arguments come in name value pairs, in any order
	if len(command)%2 != 0 {
		return errors.ErrInvalidData
	}
	for i := 0; i < len(command); i += 2 {
		switch command[i] {
		case "status-var":
			f.StatusVar = command[i+1]
		case "reason-var":
			f.ReasonVar = command[i+1]
		default:
			return errors.ErrInvalidData
		}
	}
	if f.StatusVar == "" {
		return stderrors.New("status-var is required")
	}
	if len(condition) > 1 {
		f.Cond = condition[0]
		f.CondTest = strings.Join(condition[1:], " ")
	}
	return nil
}

func (f *DoOCSPRequest) String() string {
	var result strings.Builder
	result.WriteString("do-ocsp-request status-var ")
	result.WriteString(f.StatusVar)
	if f.ReasonVar != "" {
		result.WriteString(" reason-var ")
		result.WriteString(f.ReasonVar)
	}
	if f.Cond != "" {
		result.WriteString(" ")
		result.WriteString(f.Cond)
		result.WriteString(" ")
		result.WriteString(f.CondTest)
	}
	return result.String()
}

func (f *DoOCSPRequest) GetComment() string {
	return f.Comment
}
