// Copyright 2026 HAProxy Technologies LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package clientnative

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestModuleMajor fails when a file refers to this module under another major
// version than the one in go.mod. Each release branch has its own major, so a
// cherry-pick between branches can bring one in: bin/set-module-major.sh fixes it.
func TestModuleMajor(t *testing.T) {
	// directories that use another major on purpose
	otherMajor := map[string]string{
		"configuration/convert/v2v3": "v5",
	}

	gomod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	module := regexp.MustCompile(`(?m)^module \S+/(v[0-9]+)$`).FindSubmatch(gomod)
	if module == nil {
		t.Fatal("no major version in the module path of go.mod")
	}
	major := string(module[1])

	modulePath := regexp.MustCompile(`haproxytech/client-native/(v[0-9]+)`)
	err = filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != "." && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		switch filepath.Ext(path) {
		case ".go", ".tmpl", ".yaml", ".yml":
		default:
			return nil
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		allowed := otherMajor[filepath.ToSlash(filepath.Dir(path))]
		for _, match := range modulePath.FindAllSubmatch(content, -1) {
			if found := string(match[1]); found != major && found != allowed {
				t.Errorf("%s uses client-native/%s, the module is client-native/%s", path, found, major)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
