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
	"github.com/haproxytech/client-native/v35/config-parser/parsers/actions"
)

// setVarsFromMapAction builds the set-vars-from-map action of the tcp and http rules.
func setVarsFromMapAction(scope, mapFile, varType, cond, condTest, comment string) (*actions.SetVarsFromMap, error) {
	if scope == "" || mapFile == "" {
		return nil, NewConfError(ErrValidationError, "set-vars-from-map: var_scope and map_file have to be set")
	}
	return &actions.SetVarsFromMap{
		VarScope: scope,
		MapFile:  mapFile,
		VarType:  varType,
		Cond:     cond,
		CondTest: condTest,
		Comment:  comment,
	}, nil
}

// setVarsFromMapCheckAction builds the set-vars-from-map action of the tcp-check and http-check rules.
func setVarsFromMapCheckAction(scope, mapFile, varType, comment string) (*actions.SetVarsFromMapCheck, error) {
	if scope == "" || mapFile == "" {
		return nil, NewConfError(ErrValidationError, "set-vars-from-map: var_scope and map_file have to be set")
	}
	return &actions.SetVarsFromMapCheck{
		VarScope: scope,
		MapFile:  mapFile,
		VarType:  varType,
		Comment:  comment,
	}, nil
}

// doOCSPRequestAction builds the do-ocsp-request action of the tcp and http request rules.
func doOCSPRequestAction(statusVar, reasonVar, cond, condTest, comment string) (*actions.DoOCSPRequest, error) {
	if statusVar == "" {
		return nil, NewConfError(ErrValidationError, "do-ocsp-request: ocsp_status_var has to be set")
	}
	return &actions.DoOCSPRequest{
		StatusVar: statusVar,
		ReasonVar: reasonVar,
		Cond:      cond,
		CondTest:  condTest,
		Comment:   comment,
	}, nil
}
