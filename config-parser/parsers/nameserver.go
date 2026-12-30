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

package parsers

import (
	"github.com/haproxytech/client-native/v35/config-parser/common"
	"github.com/haproxytech/client-native/v35/config-parser/errors"
	"github.com/haproxytech/client-native/v35/config-parser/params"
	"github.com/haproxytech/client-native/v35/config-parser/types"
)

type Nameserver struct {
	data        []types.Nameserver
	preComments []string // comments that appear before the actual line
}

func (l *Nameserver) parse(line string, parts []string, comment string) (*types.Nameserver, error) {
	if len(parts) < 3 {
		return nil, &errors.ParseError{Parser: l.GetParserName(), Line: line}
	}

	ns := &types.Nameserver{
		Name:    parts[1],
		Address: parts[2],
		Comment: comment,
	}

	if len(parts) == 3 {
		return ns, nil
	}

	sp, err := params.ParseServerOptions(parts[3:])
	if err != nil {
		return nil, &errors.ParseError{Parser: l.GetParserName(), Line: line, Message: err.Error()}
	}
	ns.Params = sp

	return ns, nil
}

func (l *Nameserver) Result() ([]common.ReturnResultLine, error) {
	if len(l.data) == 0 {
		return nil, errors.ErrFetch
	}
	result := make([]common.ReturnResultLine, len(l.data))
	for i, ns := range l.data {
		result[i] = common.ReturnResultLine{
			Data:    common.SmartJoin(l.GetParserName(), ns.Name, ns.Address, params.ServerOptionsString(ns.Params)),
			Comment: ns.Comment,
		}
	}
	return result, nil
}
