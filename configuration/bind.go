// Copyright 2019 HAProxy Technologies
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package configuration

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	strfmt "github.com/go-openapi/strfmt"
	parser "github.com/haproxytech/client-native/v35/config-parser"
	parser_errors "github.com/haproxytech/client-native/v35/config-parser/errors"
	"github.com/haproxytech/client-native/v35/config-parser/params"
	"github.com/haproxytech/client-native/v35/config-parser/types"
	"github.com/haproxytech/client-native/v35/configuration/options"

	"github.com/haproxytech/client-native/v35/misc"
	"github.com/haproxytech/client-native/v35/models"
)

type Bind interface {
	GetBinds(parentType string, parentName string, transactionID string) (int64, models.Binds, error)
	GetBind(name string, parentType string, parentName string, transactionID string) (int64, *models.Bind, error)
	DeleteBind(name string, parentType string, parentName string, transactionID string, version int64) error
	CreateBind(parentType string, parentName string, data *models.Bind, transactionID string, version int64) error
	EditBind(name string, parentType string, parentName string, data *models.Bind, transactionID string, version int64) error
}

// GetBinds returns configuration version and an array of
// configured binds in the specified frontend. Returns error on fail.
func (c *client) GetBinds(parentType string, parentName string, transactionID string) (int64, models.Binds, error) {
	p, err := c.GetParser(transactionID)
	if err != nil {
		return 0, nil, err
	}

	v, err := c.GetVersion(transactionID)
	if err != nil {
		return 0, nil, err
	}

	binds, err := ParseBinds(parentType, parentName, p)
	if err != nil {
		return v, nil, c.HandleError("", parentType, parentName, "", false, err)
	}

	return v, binds, nil
}

// GetBind returns configuration version and a requested bind
// in the specified frontend. Returns error on fail or if bind does not exist.
func (c *client) GetBind(name string, parentType string, parentName string, transactionID string) (int64, *models.Bind, error) {
	p, err := c.GetParser(transactionID)
	if err != nil {
		return 0, nil, err
	}

	v, err := c.GetVersion(transactionID)
	if err != nil {
		return 0, nil, err
	}

	bind, _ := GetBindByName(name, parentType, parentName, p)
	if bind == nil {
		return v, nil, NewConfError(ErrObjectDoesNotExist, fmt.Sprintf("Bind %s does not exist in %s %s", name, parentName, parentType))
	}

	return v, bind, nil
}

// DeleteBind deletes a bind in configuration. One of version or transactionID is
// mandatory. Returns error on fail, nil on success.
func (c *client) DeleteBind(name string, parentType string, parentName string, transactionID string, version int64) error {
	p, t, err := c.loadDataForChange(transactionID, version)
	if err != nil {
		return err
	}

	bind, i := GetBindByName(name, parentType, parentName, p)
	if bind == nil {
		e := NewConfError(ErrObjectDoesNotExist, fmt.Sprintf("Bind %s does not exist in %s %s", name, parentName, parentType))
		return c.HandleError(name, parentType, parentName, t, transactionID == "", e)
	}

	if err := p.Delete(bindSectionType(parentType), parentName, "bind", i); err != nil {
		return c.HandleError(name, parentType, parentName, t, transactionID == "", err)
	}

	return c.SaveData(p, t, transactionID == "")
}

// CreateBind creates a bind in configuration. One of version or transactionID is
// mandatory. Returns error on fail, nil on success.
func (c *client) CreateBind(parentType string, parentName string, data *models.Bind, transactionID string, version int64) error {
	if c.UseModelsValidation {
		validationErr := data.Validate(strfmt.Default)
		if validationErr != nil {
			return NewConfError(ErrValidationError, validationErr.Error())
		}
		validationErr = validateParams(data)
		if validationErr != nil {
			return NewConfError(ErrValidationError, validationErr.Error())
		}
	}

	p, t, err := c.loadDataForChange(transactionID, version)
	if err != nil {
		return err
	}

	bind, _ := GetBindByName(data.Name, parentType, parentName, p)
	if bind != nil {
		e := NewConfError(ErrObjectAlreadyExists, fmt.Sprintf("bind %s already exists in %s %s", data.Name, parentName, parentType))
		return c.HandleError(data.Name, parentType, parentName, t, transactionID == "", e)
	}

	if err := p.Insert(bindSectionType(parentType), parentName, "bind", SerializeBind(*data, &c.ConfigurationOptions), -1); err != nil {
		return c.HandleError(data.Name, parentType, parentName, t, transactionID == "", err)
	}

	return c.SaveData(p, t, transactionID == "")
}

// EditBind edits a bind in configuration. One of version or transactionID is
// mandatory. Returns error on fail, nil on success.
func (c *client) EditBind(name string, parentType string, parentName string, data *models.Bind, transactionID string, version int64) error {
	if c.UseModelsValidation {
		validationErr := data.Validate(strfmt.Default)
		if validationErr != nil {
			return NewConfError(ErrValidationError, validationErr.Error())
		}
		validationErr = validateParams(data)
		if validationErr != nil {
			return NewConfError(ErrValidationError, validationErr.Error())
		}
	}
	p, t, err := c.loadDataForChange(transactionID, version)
	if err != nil {
		return err
	}

	bind, i := GetBindByName(name, parentType, parentName, p)
	if bind == nil {
		e := NewConfError(ErrObjectDoesNotExist, fmt.Sprintf("Bind %v does not exist in %s %s", name, parentName, parentType))
		return c.HandleError(data.Name, parentType, parentType, t, transactionID == "", e)
	}

	if err := p.Set(bindSectionType(parentType), parentName, "bind", SerializeBind(*data, &c.ConfigurationOptions), i); err != nil {
		return c.HandleError(data.Name, parentType, parentName, t, transactionID == "", err)
	}

	return c.SaveData(p, t, transactionID == "")
}

func ParseBinds(parentType string, parentName string, p parser.Parser) (models.Binds, error) {
	var binds models.Binds

	data, err := p.Get(bindSectionType(parentType), parentName, "bind", false)
	if err != nil {
		if errors.Is(err, parser_errors.ErrFetch) {
			return binds, nil
		}
		return nil, err
	}

	ondiskBinds := data.([]types.Bind) //nolint:forcetypeassert
	for _, ondiskBind := range ondiskBinds {
		b := ParseBind(ondiskBind)
		if b != nil {
			binds = append(binds, b)
		}
	}
	return binds, nil
}

func ParseBind(ondiskBind types.Bind) *models.Bind {
	b := &models.Bind{}
	address, port, err := misc.ParseBindAddress(ondiskBind.Path)
	if err != nil {
		return nil
	}

	b.Address = address
	if port != "" {
		ports := strings.Split(port, "-")
		// *:<port>
		if ports[0] != "" {
			port, err := strconv.ParseInt(ports[0], 10, 64)
			if err == nil {
				b.Port = &port
			}
		}
		// *:<port-first>-<port-last>
		if b.Port != nil && len(ports) == 2 {
			portRangeEnd, err := strconv.ParseInt(ports[1], 10, 64)
			// Deny inverted interval.
			if err == nil && (*b.Port < portRangeEnd) {
				b.PortRangeEnd = &portRangeEnd
			}
		}
	}
	b.Metadata = misc.ParseMetadata(ondiskBind.Comment)
	b.BindParams, b.Name = parseBindParams(ondiskBind.Params)
	if b.Name == "" {
		b.Name = ondiskBind.Path
	}
	return b
}

func parseBindParams(bindOptions []params.BindOption) (models.BindParams, string) { //nolint:gocyclo,cyclop,maintidx,gocognit
	var b models.BindParams
	name := ""
	for _, p := range bindOptions {
		switch v := p.(type) {
		case *params.BindOptionDoubleWord:
			if v.Name == "expose-fd" && v.Value == "listeners" {
				b.ExposeFdListeners = true
			}
		case *params.BindOptionWord:
			switch v.Name {
			case "ssl":
				b.Ssl = true
			case "transparent":
				b.Transparent = true
			case "accept-proxy":
				b.AcceptProxy = true
			case "v4v6":
				b.V4v6 = true
			case "allow-0rtt":
				b.Allow0rtt = true
			case "defer-accept":
				b.DeferAccept = true
			case "force-sslv3":
				b.Sslv3 = "enabled"
				b.ForceSslv3 = true
			case "no-sslv3":
				b.Sslv3 = "disabled"
				b.NoSslv3 = true
			case "force-tlsv10":
				b.Tlsv10 = "enabled"
				b.ForceTlsv10 = true
			case "no-tlsv10":
				b.Tlsv10 = "disabled"
				b.NoTlsv10 = true
			case "force-tlsv11":
				b.Tlsv11 = "enabled"
				b.ForceTlsv11 = true
			case "no-tlsv11":
				b.Tlsv11 = "disabled"
				b.NoTlsv11 = true
			case "force-tlsv12":
				b.Tlsv12 = "enabled"
				b.ForceTlsv12 = true
			case "no-tlsv12":
				b.Tlsv12 = "disabled"
				b.NoTlsv12 = true
			case "force-tlsv13":
				b.Tlsv13 = "enabled"
				b.ForceTlsv13 = true
			case "no-tlsv13":
				b.Tlsv13 = "disabled"
				b.NoTlsv13 = true
			case "generate-certificates":
				b.GenerateCertificates = true
			case "no-ca-names":
				b.NoCaNames = true
			case "no-tls-tickets":
				b.NoTLSTickets = true
				b.TLSTickets = "disabled"
			case "tls-tickets":
				b.TLSTickets = "enabled"
			case "prefer-client-ciphers":
				b.PreferClientCiphers = true
			case "strict-sni":
				b.StrictSni = true
				b.ForceStrictSni = "enabled"
			case "no-strict-sni":
				b.NoStrictSni = true
				b.ForceStrictSni = "disabled"
			case "tfo":
				b.Tfo = true
			case "v6only":
				b.V6only = true
			case "quic-force-retry":
				b.QuicForceRetry = true
			case "no-alpn":
				b.NoAlpn = true
			}
		case *params.BindOptionValue:
			switch v.Name {
			case "name":
				name = v.Value
			case "tcp-ut":
				b.TCPUserTimeout = misc.ParseTimeout(v.Value)
			case "tcp-ss":
				tcpss, err := strconv.ParseInt(v.Value, 10, 64)
				if err == nil {
					b.TCPSs = tcpss
				}
			case "tcp-md5sig":
				b.TCPMd5sig = v.Value
			case "crt":
				if b.SslCertificate == "" {
					b.SslCertificate = v.Value
				} else {
					b.SslCertificate = fmt.Sprintf("%s:%s", b.SslCertificate, v.Value)
				}
			case "ca-file":
				b.SslCafile = v.Value
			case "ca-verify-file":
				b.CaVerifyFile = v.Value
			case "verify":
				b.Verify = v.Value
			case "alpn":
				b.Alpn = v.Value
			case "accept-netscaler-cip":
				mn, err := strconv.ParseInt(v.Value, 10, 64)
				if err == nil {
					b.AcceptNetscalerCip = mn
				}
			case "backlog":
				b.Backlog = v.Value
			case "curves":
				b.Curves = v.Value
			case "ecdhe":
				b.Ecdhe = v.Value
			case "ca-ignore-err":
				b.CaIgnoreErr = v.Value
			case "ca-sign-file":
				b.CaSignFile = v.Value
			case "ca-sign-pass":
				b.CaSignPass = v.Value
			case "cc":
				b.Cc = v.Value
			case "ciphers":
				b.Ciphers = v.Value
			case "ciphersuites":
				b.Ciphersuites = v.Value
			case "client-sigalgs":
				b.ClientSigalgs = v.Value
			case "crl-file":
				b.CrlFile = v.Value
			case "crt-ignore-err":
				b.CrtIgnoreErr = v.Value
			case "crt-list":
				if b.CrtList == "" {
					b.CrtList = v.Value
				} else {
					b.CrtList = fmt.Sprintf("%s:%s", b.CrtList, v.Value)
				}
			case "default-crt":
				if b.DefaultCrtList == nil {
					b.DefaultCrtList = []string{}
				}
				b.DefaultCrtList = append(b.DefaultCrtList, v.Value)
			case "gid":
				gid, err := strconv.ParseInt(v.Value, 10, 64)
				if err == nil {
					b.Gid = gid
				}
			case "group":
				b.Group = v.Value
			case "id":
				b.ID = v.Value
			case "idle-ping":
				b.IdlePing = misc.ParseTimeout(v.Value)
			case "http-hardening":
				b.HTTPHardening = v.Value
			case "guid-prefix":
				b.GUIDPrefix = v.Value
			case "interface":
				b.Interface = v.Value
			case "label":
				b.Label = v.Value
			case "level":
				b.Level = v.Value
			case "severity-output":
				b.SeverityOutput = v.Value
			case "maxconn":
				m, err := strconv.ParseInt(v.Value, 10, 64)
				if err == nil {
					b.Maxconn = m
				}
			case "mode":
				b.Mode = v.Value
			case "mss":
				b.Mss = v.Value
			case "namespace":
				b.Namespace = v.Value
			case "nbconn":
				n, err := strconv.ParseInt(v.Value, 10, 64)
				if err == nil {
					b.Nbconn = n
				}
			case "nice":
				n, err := strconv.ParseInt(v.Value, 10, 64)
				if err == nil {
					b.Nice = n
				}
			case "npn":
				b.Npn = v.Value
			case "proto":
				b.Proto = v.Value
			case "shards":
				b.Shards = v.Value
			case "sigalgs":
				b.Sigalgs = v.Value
			case "ssl-max-ver":
				b.SslMaxVer = v.Value
			case "ssl-min-ver":
				b.SslMinVer = v.Value
			case "thread":
				b.Thread = v.Value
			case "tls-ticket-keys":
				b.TLSTicketKeys = v.Value
			case "uid":
				b.UID = v.Value
			case "user":
				b.User = v.Value
			case "quic-socket":
				b.QuicSocket = v.Value
			}
		case *params.BindOptionParams:
			if v.Name == "quic-cc-algo" {
				b.QuicCcAlgo = v.Value
				switch len(v.Params) {
				case 1:
					b.QuicCcAlgoMaxWindow = new(*misc.ParseSize(v.Params[0]) / 1024)
				case 2:
					if len(v.Params[0]) > 0 {
						b.QuicCcAlgoMaxWindow = new(*misc.ParseSize(v.Params[0]) / 1024)
					}
					n, err := strconv.ParseInt(v.Params[1], 10, 64)
					if err == nil {
						b.QuicCcAlgoBurstSize = &n
					}
				}
			}
		case *params.BindOptionOnOff:
			if v.Name == "ktls" {
				b.Ktls = v.Value
			}
		}
	}
	return b, name
}

func SerializeBind(b models.Bind, opt *options.ConfigurationOptions) types.Bind {
	bind := types.Bind{
		Params: []params.BindOption{},
	}
	if b.Port != nil {
		portOrRange := strconv.FormatInt(*b.Port, 10)
		if b.PortRangeEnd != nil {
			portOrRange = fmt.Sprintf("%v-%v", portOrRange, strconv.FormatInt(*b.PortRangeEnd, 10))
		}
		bind.Path = fmt.Sprintf("%s:%v", misc.SanitizeIPv6Address(b.Address), portOrRange)
	} else {
		bind.Path = b.Address
	}
	comment, err := misc.SerializeMetadata(b.Metadata)
	if err == nil {
		bind.Comment = comment
	}
	bind.Params = serializeBindParams(b.BindParams, b.Name, bind.Path, opt)
	return bind
}

func serializeBindParams(b models.BindParams, name string, path string, opt *options.ConfigurationOptions) []params.BindOption { //nolint:gocognit,gocyclo,cyclop,maintidx
	var options []params.BindOption
	if name != "" {
		options = append(options, &params.BindOptionValue{Name: "name", Value: name})
	} else if path != "" {
		options = append(options, &params.BindOptionValue{Name: "name", Value: path})
	}
	if b.SslCertificate != "" {
		certs := strings.SplitSeq(b.SslCertificate, ":")
		for cert := range certs {
			options = append(options, &params.BindOptionValue{Name: "crt", Value: cert})
		}
	}
	if b.SslCafile != "" {
		options = append(options, &params.BindOptionValue{Name: "ca-file", Value: b.SslCafile})
	}
	if b.CaVerifyFile != "" {
		options = append(options, &params.BindOptionValue{Name: "ca-verify-file", Value: b.CaVerifyFile})
	}
	if b.TCPSs != 0 {
		options = append(options, &params.BindOptionValue{Name: "tcp-ss", Value: strconv.FormatInt(b.TCPSs, 10)})
	}
	if b.TCPUserTimeout != nil {
		options = append(options, &params.BindOptionValue{Name: "tcp-ut", Value: strconv.FormatInt(*b.TCPUserTimeout, 10)})
	}
	if b.TCPMd5sig != "" {
		options = append(options, &params.BindOptionValue{Name: "tcp-md5sig", Value: b.TCPMd5sig})
	}
	if b.Ssl {
		options = append(options, &params.BindOptionWord{Name: "ssl"})
	}
	if b.V4v6 {
		options = append(options, &params.BindOptionWord{Name: "v4v6"})
	}
	if b.Verify != "" {
		options = append(options, &params.BindOptionValue{Name: "verify", Value: b.Verify})
	}
	if b.Alpn != "" {
		options = append(options, &params.BindOptionValue{Name: "alpn", Value: b.Alpn})
	}
	if b.Transparent {
		options = append(options, &params.BindOptionWord{Name: "transparent"})
	}
	if b.AcceptProxy {
		options = append(options, &params.BindOptionWord{Name: "accept-proxy"})
	}
	if b.Allow0rtt {
		options = append(options, &params.BindOptionWord{Name: "allow-0rtt"})
	}
	if b.AcceptNetscalerCip != 0 {
		options = append(options, &params.BindOptionValue{Name: "accept-netscaler-cip", Value: strconv.FormatInt(b.AcceptNetscalerCip, 10)})
	}
	if b.Backlog != "" {
		options = append(options, &params.BindOptionValue{Name: "backlog", Value: b.Backlog})
	}
	if b.Curves != "" {
		options = append(options, &params.BindOptionValue{Name: "curves", Value: b.Curves})
	}
	if b.Ecdhe != "" {
		options = append(options, &params.BindOptionValue{Name: "ecdhe", Value: b.Ecdhe})
	}
	if b.CaIgnoreErr != "" {
		options = append(options, &params.BindOptionValue{Name: "ca-ignore-err", Value: b.CaIgnoreErr})
	}
	if b.CaSignFile != "" {
		options = append(options, &params.BindOptionValue{Name: "ca-sign-file", Value: b.CaSignFile})
	}
	if b.CaSignPass != "" {
		options = append(options, &params.BindOptionValue{Name: "ca-sign-pass", Value: b.CaSignPass})
	}
	if b.Cc != "" {
		options = append(options, &params.BindOptionValue{Name: "cc", Value: b.Cc})
	}
	if b.Ciphers != "" {
		options = append(options, &params.BindOptionValue{Name: "ciphers", Value: b.Ciphers})
	}
	if b.Ciphersuites != "" {
		options = append(options, &params.BindOptionValue{Name: "ciphersuites", Value: b.Ciphersuites})
	}
	if b.ClientSigalgs != "" {
		options = append(options, &params.BindOptionValue{Name: "client-sigalgs", Value: b.ClientSigalgs})
	}
	if b.CrlFile != "" {
		options = append(options, &params.BindOptionValue{Name: "crl-file", Value: b.CrlFile})
	}
	if b.CrtIgnoreErr != "" {
		options = append(options, &params.BindOptionValue{Name: "crt-ignore-err", Value: b.CrtIgnoreErr})
	}
	if b.CrtList != "" {
		for crtList := range strings.SplitSeq(b.CrtList, ":") {
			options = append(options, &params.BindOptionValue{Name: "crt-list", Value: crtList})
		}
	}
	if b.DefaultCrtList != nil {
		for _, dc := range b.DefaultCrtList {
			options = append(options, &params.BindOptionValue{Name: "default-crt", Value: dc})
		}
	}
	if b.DeferAccept {
		options = append(options, &params.BindOptionWord{Name: "defer-accept"})
	}
	if b.ExposeFdListeners {
		options = append(options, &params.BindOptionDoubleWord{Name: "expose-fd", Value: "listeners"})
	}
	if b.Sslv3 == "enabled" ||
		b.ForceSslv3 {
		options = append(options, &params.BindOptionWord{Name: "force-sslv3"})
	}
	if b.Sslv3 == "disabled" ||
		b.NoSslv3 {
		options = append(options, &params.BindOptionWord{Name: "no-sslv3"})
	}
	if b.Tlsv10 == "enabled" ||
		b.ForceTlsv10 {
		options = append(options, &params.BindOptionWord{Name: "force-tlsv10"})
	}
	if b.Tlsv10 == "disabled" ||
		b.NoTlsv10 {
		options = append(options, &params.BindOptionWord{Name: "no-tlsv10"})
	}
	if b.Tlsv11 == "enabled" ||
		b.ForceTlsv11 {
		options = append(options, &params.BindOptionWord{Name: "force-tlsv11"})
	}
	if b.Tlsv11 == "disabled" ||
		b.NoTlsv11 {
		options = append(options, &params.BindOptionWord{Name: "no-tlsv11"})
	}
	if b.Tlsv12 == "enabled" ||
		b.ForceTlsv12 {
		options = append(options, &params.BindOptionWord{Name: "force-tlsv12"})
	}
	if b.Tlsv12 == "disabled" ||
		b.NoTlsv12 {
		options = append(options, &params.BindOptionWord{Name: "no-tlsv12"})
	}
	if b.Tlsv13 == "enabled" ||
		b.ForceTlsv13 {
		options = append(options, &params.BindOptionWord{Name: "force-tlsv13"})
	}
	if b.Tlsv13 == "disabled" ||
		b.NoTlsv13 {
		options = append(options, &params.BindOptionWord{Name: "no-tlsv13"})
	}
	if b.TLSTickets == "disabled" ||
		b.NoTLSTickets {
		options = append(options, &params.BindOptionWord{Name: "no-tls-tickets"})
	}
	if b.TLSTickets == "enabled" {
		options = append(options, &params.BindOptionWord{Name: "tls-tickets"})
	}
	if b.GenerateCertificates {
		options = append(options, &params.BindOptionWord{Name: "generate-certificates"})
	}
	if b.Gid != 0 {
		options = append(options, &params.BindOptionValue{Name: "gid", Value: strconv.FormatInt(b.Gid, 10)})
	}
	if b.Group != "" {
		options = append(options, &params.BindOptionValue{Name: "group", Value: b.Group})
	}
	if b.GUIDPrefix != "" {
		options = append(options, &params.BindOptionValue{Name: "guid-prefix", Value: b.GUIDPrefix})
	}
	if b.ID != "" {
		options = append(options, &params.BindOptionValue{Name: "id", Value: b.ID})
	}
	if b.IdlePing != nil {
		options = append(options, &params.BindOptionValue{Name: "idle-ping", Value: misc.SerializeTime(*b.IdlePing, opt.PreferredTimeSuffix)})
	}
	if b.HTTPHardening != "" {
		options = append(options, &params.BindOptionValue{Name: "http-hardening", Value: b.HTTPHardening})
	}
	if b.Interface != "" {
		options = append(options, &params.BindOptionValue{Name: "interface", Value: b.Interface})
	}
	if b.Label != "" {
		options = append(options, &params.BindOptionValue{Name: "label", Value: b.Label})
	}
	if b.Level != "" {
		options = append(options, &params.BindOptionValue{Name: "level", Value: b.Level})
	}
	if b.SeverityOutput != "" {
		options = append(options, &params.BindOptionValue{Name: "severity-output", Value: b.SeverityOutput})
	}
	if b.Maxconn != 0 {
		options = append(options, &params.BindOptionValue{Name: "maxconn", Value: strconv.FormatInt(b.Maxconn, 10)})
	}
	if b.Mode != "" {
		options = append(options, &params.BindOptionValue{Name: "mode", Value: b.Mode})
	}
	if b.Mss != "" {
		options = append(options, &params.BindOptionValue{Name: "mss", Value: b.Mss})
	}
	if b.Namespace != "" {
		options = append(options, &params.BindOptionValue{Name: "namespace", Value: b.Namespace})
	}
	if b.Nbconn != 0 {
		options = append(options, &params.BindOptionValue{Name: "nbconn", Value: strconv.FormatInt(b.Nbconn, 10)})
	}
	if b.NoCaNames {
		options = append(options, &params.BindOptionWord{Name: "no-ca-names"})
	}
	if b.Npn != "" {
		options = append(options, &params.BindOptionValue{Name: "npn", Value: b.Npn})
	}
	if b.PreferClientCiphers {
		options = append(options, &params.BindOptionWord{Name: "prefer-client-ciphers"})
	}
	if b.Proto != "" {
		options = append(options, &params.BindOptionValue{Name: "proto", Value: b.Proto})
	}
	if b.Shards != "" {
		options = append(options, &params.BindOptionValue{Name: "shards", Value: b.Shards})
	}
	if b.Sigalgs != "" {
		options = append(options, &params.BindOptionValue{Name: "sigalgs", Value: b.Sigalgs})
	}
	if b.SslMaxVer != "" {
		options = append(options, &params.BindOptionValue{Name: "ssl-max-ver", Value: b.SslMaxVer})
	}
	if b.SslMinVer != "" {
		options = append(options, &params.BindOptionValue{Name: "ssl-min-ver", Value: b.SslMinVer})
	}
	if b.ForceStrictSni == "enabled" ||
		b.StrictSni {
		options = append(options, &params.BindOptionWord{Name: "strict-sni"})
	}
	if b.ForceStrictSni == "disabled" ||
		b.NoStrictSni {
		options = append(options, &params.BindOptionWord{Name: "no-strict-sni"})
	}
	if b.Tfo {
		options = append(options, &params.BindOptionWord{Name: "tfo"})
	}
	if b.Thread != "" {
		options = append(options, &params.BindOptionValue{Name: "thread", Value: b.Thread})
	}
	if b.TLSTicketKeys != "" {
		options = append(options, &params.BindOptionValue{Name: "tls-ticket-keys", Value: b.TLSTicketKeys})
	}
	if b.V6only {
		options = append(options, &params.BindOptionWord{Name: "v6only"})
	}
	if b.UID != "" {
		options = append(options, &params.BindOptionValue{Name: "uid", Value: b.UID})
	}
	if b.User != "" {
		options = append(options, &params.BindOptionValue{Name: "user", Value: b.User})
	}
	if b.QuicCcAlgo != "" {
		var p []string
		if b.QuicCcAlgoMaxWindow != nil {
			p = append(p, misc.SerializeSize(*b.QuicCcAlgoMaxWindow*1024))
		}
		if b.QuicCcAlgoBurstSize != nil {
			if len(p) == 0 {
				p = append(p, "")
			}
			p = append(p, strconv.FormatInt(*b.QuicCcAlgoBurstSize, 10))
		}

		options = append(options, &params.BindOptionParams{Name: "quic-cc-algo", Value: b.QuicCcAlgo, Params: p})
	}
	if b.QuicForceRetry {
		options = append(options, &params.BindOptionWord{Name: "quic-force-retry"})
	}
	if b.QuicSocket != "" {
		options = append(options, &params.BindOptionValue{Name: "quic-socket", Value: b.QuicSocket})
	}
	if b.NoAlpn {
		options = append(options, &params.BindOptionWord{Name: "no-alpn"})
	}
	if b.Nice != 0 {
		options = append(options, &params.BindOptionValue{Name: "nice", Value: strconv.FormatInt(b.Nice, 10)})
	}
	if b.Ktls != "" {
		options = append(options, &params.BindOptionOnOff{Name: "ktls", Value: b.Ktls})
	}
	return options
}

func GetBindByName(name string, parentType string, parentName string, p parser.Parser) (*models.Bind, int) {
	binds, err := ParseBinds(parentType, parentName, p)
	if err != nil {
		return nil, 0
	}

	for i, b := range binds {
		if b.Name == name {
			return b, i
		}
	}
	return nil, 0
}

func validateParams(data *models.Bind) error {
	if data.Port != nil {
		if data.PortRangeEnd != nil && *data.PortRangeEnd <= *data.Port {
			return fmt.Errorf("port upper bound %d less or equal than lower bound %d in bind %s", *data.PortRangeEnd, *data.Port, data.Name)
		}
		return nil
	}
	if data.Address != "" {
		return nil
	}
	return fmt.Errorf("missing port or address in bind %s", data.Name)
}

func bindSectionType(parentType string) parser.Section {
	var sectionType parser.Section
	switch parentType {
	case FrontendParentName:
		sectionType = parser.Frontends
	case LogForwardParentName:
		sectionType = parser.LogForward
	case PeersParentName:
		sectionType = parser.Peers
	}
	return sectionType
}
