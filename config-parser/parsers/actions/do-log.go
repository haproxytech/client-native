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

//nolint:dupl
package actions

import (
	stderrors "errors"
	"strings"

	"github.com/haproxytech/client-native/v35/config-parser/common"
	"github.com/haproxytech/client-native/v35/config-parser/types"
)

type DoLog struct {
	Profile  string
	Loggers  []string
	Cond     string
	CondTest string
	Comment  string
}

func (f *DoLog) Parse(parts []string, parserType types.ParserType, comment string) error {
	if comment != "" {
		f.Comment = comment
	}
	var command []string
	var minLen int
	switch parserType {
	case types.HTTP, types.QUIC:
		command = parts[1:]
		minLen = 2
	case types.TCP:
		command = parts[2:]
		minLen = 3
	}
	if len(parts) == minLen {
		return nil
	}
	// command[0] is "do-log". The remaining tokens are an optional
	// "profile <name>" and an optional "to <loggers_list>", in any order,
	// plus an optional "if|unless <cond>".
	rest := command[1:]
	var hasProfile, hasLoggers bool
arguments:
	for len(rest) >= 2 {
		switch {
		case rest[0] == "profile" && !hasProfile:
			f.Profile = rest[1]
			hasProfile = true
		case rest[0] == "to" && !hasLoggers:
			loggers, ok := common.SplitLoggers(rest[1])
			if !ok {
				return stderrors.New("invalid loggers list")
			}
			f.Loggers = loggers
			hasLoggers = true
		default:
			break arguments
		}
		rest = rest[2:]
	}
	if len(rest) == 0 {
		return nil
	}
	if len(rest) < 2 {
		return stderrors.New("not enough params")
	}
	tokens, condition := common.SplitRequest(rest)
	if len(tokens) != 0 || len(condition) < 2 {
		return stderrors.New("not enough params")
	}
	f.Cond = condition[0]
	f.CondTest = strings.Join(condition[1:], " ")
	return nil
}

func (f *DoLog) String() string {
	var b strings.Builder
	b.WriteString("do-log")
	if f.Profile != "" {
		b.WriteString(" profile ")
		b.WriteString(f.Profile)
	}
	if len(f.Loggers) > 0 {
		b.WriteString(" to ")
		b.WriteString(strings.Join(f.Loggers, ","))
	}
	if f.Cond != "" {
		b.WriteString(" ")
		b.WriteString(f.Cond)
		b.WriteString(" ")
		b.WriteString(f.CondTest)
	}
	return b.String()
}

func (f *DoLog) GetComment() string {
	return f.Comment
}
