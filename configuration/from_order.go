// Copyright 2026 HAProxy Technologies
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

package configuration

import (
	"slices"
	"strings"

	"github.com/haproxytech/client-native/v35/misc"
)

// getLocalFromTarget returns the server or default-server of this
// section that a `from` origin references.
// It returns "" for none, be: origins and cross-section references:
// those do not order within the section.
func getLocalFromTarget(sectionName, from string) string {
	origin, ok := strings.CutPrefix(from, "srv:")
	if !ok {
		return ""
	}
	if backend, name, found := strings.Cut(origin, "/"); found {
		if backend != sectionName {
			return ""
		}
		return name
	}
	return origin
}

// getServerFromDeps returns what a `from` origin copies within the section: "" is the
// unnamed default-server set. None and cross-section origins copy nothing.
func getServerFromDeps(sectionName, from string) []string {
	if from == "be:" || from == "be:"+sectionName {
		return []string{""}
	}
	if target := getLocalFromTarget(sectionName, from); target != "" {
		return []string{target}
	}
	return nil
}

// selfOrigin reports whether from names the set or server itself.
func selfOrigin(sectionName, lineName, from string) bool {
	deps := getServerFromDeps(sectionName, from)
	return len(deps) == 1 && deps[0] == lineName
}

// orderFromLines reorders lines so that each line comes after the lines it
// copies from, and reports whether the order changed.
//
// Lines are never merged: a line follows the declaration of its origin that
// it read, which is not necessarily the last one. The edited line (editedName)
// is the exception and always follows the final one. See getDependenciesFromLines.
//
// Lines with no constraint between them keep their relative order, so valid
// input comes back unchanged. Dependency cycles are not detected.
func orderFromLines[T any](lines []T, parentName, editedName string, name func(T) string, origins func(T) []string) ([]T, bool) {
	if len(lines) < 2 {
		return lines, false
	}
	order := misc.SortByDependency(getDependenciesFromLines(lines, parentName, editedName, name, origins), func(deps []int) []int { return deps })
	ordered := make([]T, 0, len(lines))
	changed := false
	for i := range order {
		changed = changed || i != len(ordered)
		ordered = append(ordered, lines[i])
	}
	return ordered, changed
}

// getDependenciesFromLines maps each line index to the line indices it must follow.
func getDependenciesFromLines[T any](lines []T, parentName, editedName string, name func(T) string, origins func(T) []string) map[int][]int {
	mustFollow := make(map[int][]int, len(lines))

	// declarations[x] = ascending line indices that declare server with name x.
	declarations := make(map[string][]int, len(lines))

	// Pass #1: consequent declarations of server x must follow the previous declarations of the same name
	for i, line := range lines {
		lineName := name(line)
		mustFollow[i] = nil
		if prev := declarations[lineName]; len(prev) > 0 {
			mustFollow[i] = append(mustFollow[i], prev[len(prev)-1])
		}
		declarations[lineName] = append(declarations[lineName], i)
	}

	// Pass #2: a line with a from origin must follow the version it reads,
	// and the next (duplicate) declaration of that origin must wait for this line.
	for i, line := range lines {
		lineName := name(line)
		isEditedLine := lineName == editedName

		for _, from := range origins(line) {
			fromDependencies := getServerFromDeps(parentName, from)
			if len(fromDependencies) == 0 {
				continue
			}

			target := fromDependencies[0]
			// Self referencing is a no-op
			if target == lineName {
				continue
			}
			targetDeclarations := declarations[target]
			// This line's origin has no declaration, so there's nothing to add
			if len(targetDeclarations) == 0 {
				continue
			}

			// Split targetDeclarations into targetDeclarations[:split] (before line i) and targetDeclarations[split:] (after).
			split, _ := slices.BinarySearch(targetDeclarations, i)
			if isEditedLine || (split == 0 && target != "") {
				// This line has been updated; OR
				// All the declarations of its origin are after
				// Either way, this line follows the latest declaration overall of its origin
				split = len(targetDeclarations)
			}

			if split > 0 {
				// This line has to follow the latest declaration of its origin before the split
				mustFollow[i] = append(mustFollow[i], targetDeclarations[split-1])
			}
			if split < len(targetDeclarations) {
				// All declarations of this line's origin must come after this line
				mustFollow[targetDeclarations[split]] = append(mustFollow[targetDeclarations[split]], i)
			}
		}
	}

	return mustFollow
}
