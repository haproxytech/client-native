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

// EffectiveDefaults is effectiveDefaults for the tests of this package.
func EffectiveDefaults(p Parser, t Section, name string) string {
	cp, ok := p.(*configParser)
	if !ok {
		return ""
	}
	cp.lock()
	defer cp.unLock()
	return cp.effectiveDefaults(t, name)
}
