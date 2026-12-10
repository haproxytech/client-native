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
	"strconv"
	"strings"

	"github.com/haproxytech/client-native/v35/config-parser/common"
	"github.com/haproxytech/client-native/v35/config-parser/errors"
	"github.com/haproxytech/client-native/v35/config-parser/types"
	"github.com/haproxytech/client-native/v35/misc"
)

type Source struct {
	data        *types.Source
	preComments []string // comments that appear before the actual line
}

func (s *Source) Parse(line string, parts []string, comment string) (string, error) {
	if len(parts) < 2 {
		return "", &errors.ParseError{Parser: "Source", Line: line}
	}
	if parts[0] != "source" {
		return "", &errors.ParseError{Parser: "Source", Line: line}
	}
	s.data = &types.Source{
		Comment: comment,
	}
	address, port := common.ParseAddress(parts[1])

	s.data.Address = address
	if port != nil {
		s.data.Port = *port
	}
	for i := 2; i < len(parts); i++ {
		element := parts[i]
		switch element {
		case "usesrc":
			s.data.UseSrc = true
			i++
			if i >= len(parts) {
				s.data = nil
				return "", &errors.ParseError{Parser: "Source", Line: line}
			}
			switch {
			case strings.HasPrefix(parts[i], "clientip"):
				s.data.ClientIP = true
			case strings.HasPrefix(parts[i], "client"):
				s.data.Client = true
			case strings.HasPrefix(parts[i], "hdr_ip"):
				s.data.HdrIP = true
				param := strings.TrimPrefix(parts[i], "hdr_ip(")
				param = strings.TrimRight(param, ")")
				if strings.Contains(param, ",") {
					HdrAndOcc := strings.Split(param, ",")
					s.data.Hdr = HdrAndOcc[0]
					s.data.Occ = HdrAndOcc[1]
				} else {
					s.data.Hdr = param
				}
			default:
				address, port := common.ParseAddress(parts[i])
				s.data.AddressSecond = address
				if port != nil {
					s.data.PortSecond = *port
				}
			}
		case "interface":
			i++
			if i >= len(parts) {
				s.data = nil
				return "", &errors.ParseError{Parser: "Source", Line: line}
			}
			s.data.Interface = parts[i]
		}
	}
	return "", nil
}

func (s *Source) Result() ([]common.ReturnResultLine, error) {
	if s.data == nil {
		return nil, errors.ErrFetch
	}
	var sb strings.Builder
	sb.WriteString("source")
	sb.WriteString(" ")
	sb.WriteString(sourceAddress(s.data.Address, s.data.Port))
	if s.data.UseSrc {
		sb.WriteString(" ")
		sb.WriteString("usesrc")
		sb.WriteString(" ")
		if s.data.Client {
			sb.WriteString("client")
		}
		if s.data.ClientIP {
			sb.WriteString("clientip")
		}
		if s.data.HdrIP {
			sb.WriteString("hdr_ip(")
			sb.WriteString(s.data.Hdr)
			if s.data.Occ != "" {
				sb.WriteString(",")
				sb.WriteString(s.data.Occ)
			}
			sb.WriteString(")")
		}
		if s.data.AddressSecond != "" {
			sb.WriteString(sourceAddress(s.data.AddressSecond, s.data.PortSecond))
		}
	}
	if s.data.Interface != "" {
		sb.WriteString(" ")
		sb.WriteString("interface")
		sb.WriteString(" ")
		sb.WriteString(s.data.Interface)
	}
	return []common.ReturnResultLine{
		{
			Data:    sb.String(),
			Comment: s.data.Comment,
		},
	}, nil
}

// sourceAddress writes an address back in the form HAProxy accepts: brackets
// around an IPv6 address, after the family prefix when there is one.
func sourceAddress(address string, port int64) string {
	address = misc.SanitizeIPv6Address(address)
	if port <= 0 {
		return address
	}
	return address + ":" + strconv.FormatInt(port, 10)
}
