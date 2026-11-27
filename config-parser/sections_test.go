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

package parser

import (
	"go/ast"
	goparser "go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestSections(t *testing.T) {
	sections := Sections()
	if !slices.IsSorted(sections) {
		t.Errorf("sections not sorted: %v", sections)
	}
	want := declaredSections(t)
	// Not haproxy.cfg sections: comments, and SPOE ones live in their own files.
	want = slices.DeleteFunc(want, func(s Section) bool {
		return slices.Contains([]Section{Comments, SPOEAgent, SPOEGroup, SPOEMessage}, s)
	})
	slices.Sort(want)
	if !slices.Equal(sections, want) {
		t.Errorf("Sections() = %v, declared constants = %v", sections, want)
	}
}

// declaredSections reads every Section constant from the package source.
func declaredSections(t *testing.T) []Section {
	t.Helper()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var sections []Section
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		f, err := goparser.ParseFile(token.NewFileSet(), file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range f.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.CONST {
				continue
			}
			for _, spec := range gen.Specs {
				value, ok := spec.(*ast.ValueSpec)
				if !ok || len(value.Values) != 1 {
					continue
				}
				if typ, ok := value.Type.(*ast.Ident); !ok || typ.Name != "Section" {
					continue
				}
				lit, ok := value.Values[0].(*ast.BasicLit)
				if !ok {
					continue
				}
				name, err := strconv.Unquote(lit.Value)
				if err != nil {
					t.Fatal(err)
				}
				sections = append(sections, Section(name))
			}
		}
	}
	if len(sections) == 0 {
		t.Fatal("no Section constants found")
	}
	return sections
}
