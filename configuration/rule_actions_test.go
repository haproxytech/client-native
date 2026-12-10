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
	"strings"
	"testing"

	strfmt "github.com/go-openapi/strfmt"
	parser "github.com/haproxytech/client-native/v35/config-parser"
	parser_options "github.com/haproxytech/client-native/v35/config-parser/options"
	config_options "github.com/haproxytech/client-native/v35/configuration/options"
	"github.com/haproxytech/client-native/v35/models"
)

// TestSetVarsFromMapAndDoOCSPRequestRoundTrip reads the HAProxy 3.5 actions of
// every rule set that takes them and writes them back unchanged.
func TestSetVarsFromMapAndDoOCSPRequestRoundTrip(t *testing.T) {
	lines := []string{
		"http-request set-vars-from-map(txn,/etc/haproxy/vars.map)",
		"http-request set-vars-from-map(req,/etc/haproxy/limits.map,int) if TRUE",
		"http-request do-ocsp-request status-var txn.ocsp_status",
		"http-request do-ocsp-request status-var txn.ocsp_status reason-var txn.ocsp_reason unless FALSE",
		"http-response set-vars-from-map(res,/etc/haproxy/flags.map,bool)",
		"http-after-response set-vars-from-map(txn,/etc/haproxy/vars.map,str) if TRUE",
		"tcp-request connection set-vars-from-map(sess,/etc/haproxy/vars.map)",
		"tcp-request session set-vars-from-map(sess,/etc/haproxy/limits.map,int) if TRUE",
		"tcp-request content set-vars-from-map(txn,/etc/haproxy/vars.map)",
		"tcp-request content do-ocsp-request status-var txn.ocsp_status reason-var txn.ocsp_reason if TRUE",
		"tcp-response content set-vars-from-map(res,/etc/haproxy/vars.map) if TRUE",
	}
	// tcp-response rules live in a backend, all the others in a frontend
	last := len(lines) - 1
	config := "frontend f\n  " + strings.Join(lines[:last], "\n  ") + "\nbackend b\n  " + lines[last] + "\n"
	p, err := parser.New(parser_options.String(config))
	if err != nil {
		t.Fatal(err)
	}
	opt := &config_options.ConfigurationOptions{}
	var got []string

	httpReq, err := ParseHTTPRequestRules(FrontendParentName, "f", p)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range httpReq {
		if err = r.Validate(strfmt.Default); err != nil {
			t.Fatal(err)
		}
		a, serr := SerializeHTTPRequestRule(*r, opt)
		if serr != nil {
			t.Fatal(serr)
		}
		got = append(got, "http-request "+a.String())
	}
	httpRes, err := ParseHTTPResponseRules(FrontendParentName, "f", p)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range httpRes {
		if err = r.Validate(strfmt.Default); err != nil {
			t.Fatal(err)
		}
		a, serr := SerializeHTTPResponseRule(*r, opt)
		if serr != nil {
			t.Fatal(serr)
		}
		got = append(got, "http-response "+a.String())
	}
	httpAfter, err := ParseHTTPAfterRules(FrontendParentName, "f", p)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range httpAfter {
		if err = r.Validate(strfmt.Default); err != nil {
			t.Fatal(err)
		}
		a, serr := SerializeHTTPAfterRule(*r)
		if serr != nil {
			t.Fatal(serr)
		}
		got = append(got, "http-after-response "+a.String())
	}
	tcpReq, err := ParseTCPRequestRules(FrontendParentName, "f", p)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range tcpReq {
		if err = r.Validate(strfmt.Default); err != nil {
			t.Fatal(err)
		}
		a, serr := SerializeTCPRequestRule(*r, opt)
		if serr != nil {
			t.Fatal(serr)
		}
		got = append(got, "tcp-request "+a.String())
	}
	tcpRes, err := ParseTCPResponseRules(BackendParentName, "b", p)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range tcpRes {
		if err = r.Validate(strfmt.Default); err != nil {
			t.Fatal(err)
		}
		a, serr := SerializeTCPResponseRule(*r, opt)
		if serr != nil {
			t.Fatal(serr)
		}
		got = append(got, "tcp-response "+a.String())
	}

	if strings.Join(got, "\n") != strings.Join(lines, "\n") {
		t.Fatalf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(lines, "\n"))
	}

	if httpReq[1].VarScope != "req" || httpReq[1].MapFile != "/etc/haproxy/limits.map" || httpReq[1].VarType != "int" {
		t.Fatalf("set-vars-from-map not parsed: %#v", httpReq[1])
	}
	if httpReq[3].OcspStatusVar != "txn.ocsp_status" || httpReq[3].OcspReasonVar != "txn.ocsp_reason" || httpReq[3].Cond != "unless" {
		t.Fatalf("do-ocsp-request not parsed: %#v", httpReq[3])
	}
	if tcpReq[1].Type != models.TCPRequestRuleTypeSession || tcpReq[1].VarType != "int" {
		t.Fatalf("tcp-request session set-vars-from-map not parsed: %#v", tcpReq[1])
	}
}

// TestSetVarsFromMapAndDoOCSPRequestRejectIncomplete refuses rules that would
// be written as a line HAProxy cannot read.
func TestSetVarsFromMapAndDoOCSPRequestRejectIncomplete(t *testing.T) {
	opt := &config_options.ConfigurationOptions{}
	if _, err := SerializeHTTPRequestRule(models.HTTPRequestRule{Type: "set-vars-from-map", VarScope: "txn"}, opt); err == nil {
		t.Fatal("http-request set-vars-from-map without map_file was accepted")
	}
	if _, err := SerializeHTTPRequestRule(models.HTTPRequestRule{Type: "do-ocsp-request", OcspReasonVar: "txn.r"}, opt); err == nil {
		t.Fatal("http-request do-ocsp-request without ocsp_status_var was accepted")
	}
	if _, err := SerializeHTTPResponseRule(models.HTTPResponseRule{Type: "set-vars-from-map", MapFile: "/m"}, opt); err == nil {
		t.Fatal("http-response set-vars-from-map without var_scope was accepted")
	}
	if _, err := SerializeHTTPAfterRule(models.HTTPAfterResponseRule{Type: "set-vars-from-map"}); err == nil {
		t.Fatal("http-after-response set-vars-from-map without fields was accepted")
	}
	for _, ruleType := range []string{"connection", "session", "content"} {
		if _, err := SerializeTCPRequestRule(models.TCPRequestRule{Type: ruleType, Action: "set-vars-from-map", VarScope: "sess"}, opt); err == nil {
			t.Fatalf("tcp-request %s set-vars-from-map without map_file was accepted", ruleType)
		}
	}
	if _, err := SerializeTCPRequestRule(models.TCPRequestRule{Type: "content", Action: "do-ocsp-request"}, opt); err == nil {
		t.Fatal("tcp-request content do-ocsp-request without ocsp_status_var was accepted")
	}
	// do-ocsp-request only exists for tcp-request content
	if _, err := SerializeTCPRequestRule(models.TCPRequestRule{Type: "session", Action: "do-ocsp-request", OcspStatusVar: "txn.s"}, opt); err == nil {
		t.Fatal("tcp-request session do-ocsp-request was accepted")
	}
	if _, err := SerializeTCPResponseRule(models.TCPResponseRule{Type: "content", Action: "set-vars-from-map", MapFile: "/m"}, opt); err == nil {
		t.Fatal("tcp-response set-vars-from-map without var_scope was accepted")
	}

	invalid := models.HTTPRequestRule{Type: "set-vars-from-map", VarScope: "txn", MapFile: "/m", VarType: "float"}
	if err := invalid.Validate(strfmt.Default); err == nil {
		t.Fatal("var_type float passed validation")
	}
}

// TestSetVarsFromMapCheckRoundTrip covers the action in tcp-check and
// http-check rules, which share one keyword table in HAProxy.
func TestSetVarsFromMapCheckRoundTrip(t *testing.T) {
	config := `backend http
  option httpchk
  http-check set-vars-from-map(check,/etc/haproxy/flags.map,bool)

backend tcp
  option tcp-check
  tcp-check set-vars-from-map(check,/etc/haproxy/vars.map)
  tcp-check set-vars-from-map(check,/etc/haproxy/limits.map,int)
`
	p, err := parser.New(parser_options.String(config))
	if err != nil {
		t.Fatal(err)
	}
	// the parser keeps the lines as written
	if !strings.Contains(p.String(), config) {
		t.Fatalf("config was not kept:\n%s", p.String())
	}

	tcpChecks, err := ParseTCPChecks(BackendParentName, "tcp", p)
	if err != nil {
		t.Fatal(err)
	}
	if len(tcpChecks) != 2 {
		t.Fatalf("got %d tcp checks, want 2", len(tcpChecks))
	}
	want := []string{"set-vars-from-map(check,/etc/haproxy/vars.map)", "set-vars-from-map(check,/etc/haproxy/limits.map,int)"}
	for i, c := range tcpChecks {
		if err = c.Validate(strfmt.Default); err != nil {
			t.Fatal(err)
		}
		a, serr := SerializeTCPCheck(*c)
		if serr != nil {
			t.Fatal(serr)
		}
		if a.String() != want[i] {
			t.Fatalf("got %q, want %q", a.String(), want[i])
		}
	}
	if tcpChecks[1].VarScope != "check" || tcpChecks[1].MapFile != "/etc/haproxy/limits.map" || tcpChecks[1].VarType != "int" {
		t.Fatalf("tcp-check set-vars-from-map not parsed: %#v", tcpChecks[1])
	}

	httpChecks, err := ParseHTTPChecks(BackendParentName, "http", p)
	if err != nil {
		t.Fatal(err)
	}
	if len(httpChecks) != 1 {
		t.Fatalf("got %d http checks, want 1", len(httpChecks))
	}
	if err = httpChecks[0].Validate(strfmt.Default); err != nil {
		t.Fatal(err)
	}
	a, err := SerializeHTTPCheck(*httpChecks[0])
	if err != nil {
		t.Fatal(err)
	}
	if a.String() != "set-vars-from-map(check,/etc/haproxy/flags.map,bool)" {
		t.Fatalf("got %q", a.String())
	}

	if _, err = SerializeTCPCheck(models.TCPCheck{Action: "set-vars-from-map", VarScope: "check"}); err == nil {
		t.Fatal("tcp-check set-vars-from-map without map_file was accepted")
	}
	if _, err = SerializeHTTPCheck(models.HTTPCheck{Type: "set-vars-from-map", MapFile: "/m"}); err == nil {
		t.Fatal("http-check set-vars-from-map without var_scope was accepted")
	}
}
