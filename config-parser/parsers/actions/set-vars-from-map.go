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
	"slices"
	"strings"

	"github.com/haproxytech/client-native/v35/config-parser/common"
	"github.com/haproxytech/client-native/v35/config-parser/errors"
	"github.com/haproxytech/client-native/v35/config-parser/types"
)

// SetVarsFromMap is set-vars-from-map(<scope>,<map-file>[,<type>])
type SetVarsFromMap struct {
	VarScope string
	MapFile  string
	VarType  string // str (default when empty), int or bool
	Cond     string
	CondTest string
	Comment  string
}

func (f *SetVarsFromMap) Parse(parts []string, parserType types.ParserType, comment string) error {
	if comment != "" {
		f.Comment = comment
	}
	index := 1
	if parserType == types.TCP {
		index = 2
	}
	if len(parts) <= index {
		return stderrors.New("not enough params")
	}
	data, ok := strings.CutPrefix(parts[index], "set-vars-from-map(")
	if !ok {
		return errors.ErrInvalidData
	}
	data, ok = strings.CutSuffix(data, ")")
	// a quote means an unbalanced one swallowed the tokens that follow
	if !ok || strings.ContainsAny(data, "\"'") {
		return errors.ErrInvalidData
	}
	args := strings.Split(data, ",")
	if len(args) < 2 || len(args) > 3 || args[0] == "" || args[1] == "" {
		return errors.ErrInvalidData
	}
	f.VarScope = args[0]
	f.MapFile = args[1]
	if len(args) == 3 {
		if !slices.Contains([]string{"str", "int", "bool"}, args[2]) {
			return errors.ErrInvalidData
		}
		f.VarType = args[2]
	}
	command, condition := common.SplitRequest(parts[index+1:])
	if len(command) > 0 {
		return errors.ErrInvalidData
	}
	if len(condition) > 1 {
		f.Cond = condition[0]
		f.CondTest = strings.Join(condition[1:], " ")
	}
	return nil
}

func (f *SetVarsFromMap) String() string {
	var result strings.Builder
	result.WriteString("set-vars-from-map(")
	result.WriteString(f.VarScope)
	result.WriteString(",")
	result.WriteString(f.MapFile)
	if f.VarType != "" {
		result.WriteString(",")
		result.WriteString(f.VarType)
	}
	result.WriteString(")")
	if f.Cond != "" {
		result.WriteString(" ")
		result.WriteString(f.Cond)
		result.WriteString(" ")
		result.WriteString(f.CondTest)
	}
	return result.String()
}

func (f *SetVarsFromMap) GetComment() string {
	return f.Comment
}
