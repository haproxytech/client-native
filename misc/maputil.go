// Copyright 2026 HAProxy Technologies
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
package misc //nolint: revive

import (
	"cmp"
	"iter"
	"maps"
	"slices"
)

type frame[K any] struct {
	key  K
	deps []K
	next int
}

// SortedByKey iterates m in ascending key order.
// Map order is random, so serializing a map without it makes output unstable.
func SortedByKey[K cmp.Ordered, V any](m map[K]V) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for _, k := range slices.Sorted(maps.Keys(m)) {
			if !yield(k, m[k]) {
				return
			}
		}
	}
}

// SortByDependency implements DFS-based topological sorting.
// For determinism, iterates over keys in alphabetical order.
func SortByDependency[K cmp.Ordered, V any](m map[K]V, deps func(V) []K) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		done := map[K]bool{}
		var stack []frame[K]

		for _, start := range slices.Sorted(maps.Keys(m)) {
			if done[start] {
				continue
			}

			done[start] = true
			stack = append(stack, frame[K]{key: start, deps: deps(m[start])})
			for len(stack) > 0 {
				top := &stack[len(stack)-1]

				if top.next < len(top.deps) {
					d := top.deps[top.next]
					top.next++
					if _, ok := m[d]; ok && !done[d] {
						done[d] = true
						stack = append(stack, frame[K]{key: d, deps: deps(m[d])})
					}
					continue
				}

				k := top.key
				stack = stack[:len(stack)-1]
				if !yield(k, m[k]) {
					return
				}
			}
		}
	}
}
