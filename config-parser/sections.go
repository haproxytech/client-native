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

import "slices"

// Sections returns the configuration section types the parser handles, sorted.
// Comments is left out because it is not a section keyword.
func Sections() []Section {
	// Derived from the parser maps so the list cannot drift from them.
	p := &configParser{}
	p.initParserMaps()
	sections := make([]Section, 0, len(p.Parsers))
	for section := range p.Parsers {
		if section != Comments {
			sections = append(sections, section)
		}
	}
	slices.Sort(sections)
	return sections
}
