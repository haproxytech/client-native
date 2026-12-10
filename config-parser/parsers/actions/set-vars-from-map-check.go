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
	"github.com/haproxytech/client-native/v35/config-parser/errors"
	"github.com/haproxytech/client-native/v35/config-parser/types"
)

// SetVarsFromMapCheck is set-vars-from-map(<scope>,<map-file>[,<type>]) in
// tcp-check and http-check rules, which take no condition.
type SetVarsFromMapCheck struct {
	VarScope string
	MapFile  string
	VarType  string // str (default when empty), int or bool
	Comment  string
}

func (f *SetVarsFromMapCheck) Parse(parts []string, parserType types.ParserType, comment string) error {
	if comment != "" {
		f.Comment = comment
	}
	// HAProxy ignores what follows the action on a check rule
	if len(parts) != 2 {
		return errors.ErrInvalidData
	}
	// the action is the second word for both tcp-check and http-check
	action := SetVarsFromMap{}
	if err := action.Parse(parts, types.HTTP, ""); err != nil {
		return err
	}
	f.VarScope = action.VarScope
	f.MapFile = action.MapFile
	f.VarType = action.VarType
	return nil
}

func (f *SetVarsFromMapCheck) String() string {
	action := SetVarsFromMap{VarScope: f.VarScope, MapFile: f.MapFile, VarType: f.VarType}
	return action.String()
}

func (f *SetVarsFromMapCheck) GetComment() string {
	return f.Comment
}
