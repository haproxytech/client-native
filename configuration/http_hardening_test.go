// Copyright 2025 HAProxy Technologies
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
	"strings"
	"testing"

	strfmt "github.com/go-openapi/strfmt"
	parser "github.com/haproxytech/client-native/v35/config-parser"
	"github.com/haproxytech/client-native/v35/config-parser/options"
	"github.com/haproxytech/client-native/v35/models"
)

func TestParseHTTPHardening(t *testing.T) {
	config := `http-hardening base
  all on

http-hardening child from base
  reject-lowercase-method off # note
  all-delete on
`
	p, err := parser.New(options.String(config))
	if err != nil {
		t.Fatal(err)
	}

	profile, err := ParseHTTPHardening(p, "child")
	if err != nil {
		t.Fatal(err)
	}
	if profile.From != "base" {
		t.Fatalf("from = %q, want base", profile.From)
	}
	if profile.RejectLowercaseMethod != "off" || profile.AllDelete != "on" {
		t.Fatalf("unexpected checks: %#v", profile)
	}
	if profile.All != "" || profile.RejectDuplicateHostHeader != "" {
		t.Fatalf("unset checks were populated: %#v", profile)
	}
}

func TestSerializeHTTPHardeningRoundTrip(t *testing.T) {
	p, err := parser.New(options.String("http-hardening base\n\nhttp-hardening child from base\n  all on\n"))
	if err != nil {
		t.Fatal(err)
	}
	profile, err := ParseHTTPHardening(p, "child")
	if err != nil {
		t.Fatal(err)
	}

	profile.Metadata = map[string]any{"comment": "managed"}
	profile.All = "on"
	profile.RejectLowercaseMethod = "off"
	profile.RejectDuplicateHostHeader = "on"
	if err := SerializeHTTPHardening(p, profile); err != nil {
		t.Fatal(err)
	}

	reparsed, err := ParseHTTPHardening(p, "child")
	if err != nil {
		t.Fatal(err)
	}
	if reparsed.From != "base" {
		t.Fatalf("from = %q, want base", reparsed.From)
	}
	if reparsed.Metadata["comment"] != "managed" {
		t.Fatalf("metadata lost: %#v", reparsed.Metadata)
	}
	if reparsed.All != "on" || reparsed.RejectLowercaseMethod != "off" || reparsed.RejectDuplicateHostHeader != "on" {
		t.Fatalf("checks lost: %#v", reparsed)
	}
}

func TestSerializeHTTPHardeningClearsOmittedFields(t *testing.T) {
	config := `http-hardening base
  all on

http-hardening child from base # {"comment":"managed"}
  all off
`
	p, err := parser.New(options.String(config))
	if err != nil {
		t.Fatal(err)
	}
	profile, err := ParseHTTPHardening(p, "child")
	if err != nil {
		t.Fatal(err)
	}
	if profile.From != "base" || profile.All != "off" || profile.Metadata == nil {
		t.Fatalf("fixture did not parse as expected: %#v", profile)
	}

	profile.From = ""
	profile.All = ""
	profile.Metadata = nil
	if err := SerializeHTTPHardening(p, profile); err != nil {
		t.Fatal(err)
	}

	reparsed, err := ParseHTTPHardening(p, "child")
	if err != nil {
		t.Fatal(err)
	}
	if reparsed.From != "" || reparsed.All != "" || reparsed.Metadata != nil {
		t.Fatalf("omitted fields were not cleared: %#v", reparsed)
	}
}

func TestValidateHTTPHardeningParent(t *testing.T) {
	p, err := parser.New(options.String("http-hardening base\n\nhttp-hardening child\n"))
	if err != nil {
		t.Fatal(err)
	}

	if err := validateHTTPHardeningParent(p, "child", "base"); err != nil {
		t.Fatal(err)
	}
	if err := validateHTTPHardeningParent(p, "child", "trusted"); err != nil {
		t.Fatal(err)
	}
	if err := validateHTTPHardeningParent(p, "child", "auto"); err == nil {
		t.Fatal("auto parent was accepted")
	}
	if err := validateHTTPHardeningParent(p, "child", "child"); err == nil {
		t.Fatal("self parent was accepted")
	}
	if err := validateHTTPHardeningParent(p, "child", "missing"); err == nil {
		t.Fatal("missing parent was accepted")
	}
}

func TestSerializeHTTPHardeningRejectsNil(t *testing.T) {
	p, err := parser.New()
	if err != nil {
		t.Fatal(err)
	}
	if err := SerializeHTTPHardening(p, nil); err == nil {
		t.Fatal("nil profile was accepted")
	}
}

// TestHTTPHardeningHAProxy35Checks covers the checks added by HAProxy 3.5-dev13.
func TestHTTPHardeningHAProxy35Checks(t *testing.T) {
	config := `http-hardening strict from basic-web
  reject-advanced-methods off
  reject-duplicate-content-length on
  reject-forbidden-payload on
  reject-out-of-range-status on
  reject-unexpected-request-payload off
  reject-unexpected-request-upgrade on
`
	p, err := parser.New(options.String(config))
	if err != nil {
		t.Fatal(err)
	}
	profile, err := ParseHTTPHardening(p, "strict")
	if err != nil {
		t.Fatal(err)
	}
	want := models.HTTPHardening{
		Name:                           "strict",
		From:                           "basic-web",
		RejectAdvancedMethods:          "off",
		RejectDuplicateContentLength:   "on",
		RejectForbiddenPayload:         "on",
		RejectOutOfRangeStatus:         "on",
		RejectUnexpectedRequestPayload: "off",
		RejectUnexpectedRequestUpgrade: "on",
	}
	if !profile.Equal(want) {
		t.Fatalf("got %#v, want %#v", profile, want)
	}
	if err = profile.Validate(strfmt.Default); err != nil {
		t.Fatal(err)
	}

	// flip every check, then drop them all
	profile.RejectAdvancedMethods = "on"
	profile.RejectDuplicateContentLength = "off"
	profile.RejectForbiddenPayload = "off"
	profile.RejectOutOfRangeStatus = "off"
	profile.RejectUnexpectedRequestPayload = "on"
	profile.RejectUnexpectedRequestUpgrade = "off"
	if err = SerializeHTTPHardening(p, profile); err != nil {
		t.Fatal(err)
	}
	out := p.String()
	for _, line := range []string{
		"http-hardening strict from basic-web",
		"reject-advanced-methods on",
		"reject-duplicate-content-length off",
		"reject-forbidden-payload off",
		"reject-out-of-range-status off",
		"reject-unexpected-request-payload on",
		"reject-unexpected-request-upgrade off",
	} {
		if !strings.Contains(out, line) {
			t.Fatalf("missing %q in:\n%s", line, out)
		}
	}

	if err = SerializeHTTPHardening(p, &models.HTTPHardening{Name: "strict", From: "basic-web"}); err != nil {
		t.Fatal(err)
	}
	if out = p.String(); strings.Contains(out, "reject-") {
		t.Fatalf("checks were not cleared:\n%s", out)
	}

	invalid := models.HTTPHardening{Name: "strict", RejectAdvancedMethods: "enabled"}
	if err = invalid.Validate(strfmt.Default); err == nil {
		t.Fatal("reject_advanced_methods enabled passed validation")
	}
}

// TestHTTPHardeningBuiltinParents accepts the profiles HAProxy always
// provides as parents, without a section declaring them.
func TestHTTPHardeningBuiltinParents(t *testing.T) {
	p, err := parser.New(options.String("http-hardening declared\n"))
	if err != nil {
		t.Fatal(err)
	}
	for _, parent := range []string{"trusted", "untrusted", "basic-web", "declared"} {
		if err = validateHTTPHardeningParent(p, "child", parent); err != nil {
			t.Fatalf("parent %q refused: %v", parent, err)
		}
	}
	for _, parent := range []string{"auto", "child", "missing"} {
		if err = validateHTTPHardeningParent(p, "child", parent); err == nil {
			t.Fatalf("parent %q accepted", parent)
		}
	}
}
