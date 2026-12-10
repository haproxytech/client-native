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

package actions

import (
	"errors"
	"fmt"
	"strings"

	"github.com/haproxytech/client-native/v35/config-parser/common"
	"github.com/haproxytech/client-native/v35/config-parser/types"
)

type UseService struct {
	Name     string
	Cond     string
	CondTest string
	Comment  string
}

// Parse parses http-request user-service <name> [ { if | unless } <condition> ]
func (us *UseService) Parse(parts []string, parserType types.ParserType, comment string) error {
	if comment != "" {
		us.Comment = comment
	}
	var data string
	var command []string
	switch parserType {
	case types.HTTP, types.QUIC:
		if len(parts) < 3 {
			return errors.New("not enough params")
		}
		data = parts[2]
		command = parts[3:]
	case types.TCP:
		// TCP form is "tcp-request content use-service <name>": one token
		// further right than the HTTP form, so it needs parts[3].
		if len(parts) < 4 {
			return errors.New("not enough params")
		}
		data = parts[3]
		command = parts[4:]
	}
	_, condition := common.SplitRequest(command)
	us.Name = data
	if len(condition) > 1 {
		us.Cond = condition[0]
		us.CondTest = strings.Join(condition[1:], " ")
	}
	return nil
}

func (us *UseService) String() string {
	condition := ""
	if us.Cond != "" {
		condition = fmt.Sprintf(" %s %s", us.Cond, us.CondTest)
	}
	return fmt.Sprintf("use-service %s%s", us.Name, condition)
}

func (us *UseService) GetComment() string {
	return us.Comment
}
