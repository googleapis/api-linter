// Copyright 2023 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package aip0123

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/googleapis/api-linter/v2/lint"
	"github.com/googleapis/api-linter/v2/locations"
	"github.com/googleapis/api-linter/v2/rules/internal/utils"
	"google.golang.org/protobuf/reflect/protoreflect"
)

var (
	identifierRegexp = regexp.MustCompile("^{[a-z][_a-z0-9]*[a-z0-9]}$")
	collectionRegexp = regexp.MustCompile("^[a-z][A-Za-z0-9_]*$")
)

var resourceNameComponentsAlternate = &lint.MessageRule{
	Name:   lint.NewRuleName(123, "resource-name-components-alternate"),
	OnlyIf: utils.IsResource,
	LintMessage: func(m protoreflect.MessageDescriptor) []lint.Problem {
		var problems []lint.Problem
		var singletonPatterns map[string]bool
		resource := utils.GetResource(m)
		for _, p := range resource.GetPattern() {
			components := strings.Split(p, "/")
			identifierExpected := false
			afterSingleton := false
			for i, c := range components {
				if isIdentifier(c) != identifierExpected || (afterSingleton && !identifierExpected && !isCollectionSegment(c)) {
					// AIP-156 allows singleton resources to parent other resources,
					// producing adjacent static collection segments after the
					// singleton's pattern prefix.
					if identifierExpected && isCollectionSegment(c) {
						if singletonPatterns == nil {
							singletonPatterns = collectSingletonPatterns(m, resource.GetType())
						}
						if singletonPatterns[normalizePattern(components[:i])] {
							afterSingleton = true
							continue
						}
					}
					problems = append(problems, lint.Problem{
						Message:    fmt.Sprintf("Resource pattern %q must alternate between collection and identifier. %q is not an identifier", p, c),
						Descriptor: m,
						Location:   locations.MessageResource(m),
					})
					break
				}
				identifierExpected = !identifierExpected
			}
		}
		return problems
	},
}

func isIdentifier(s string) bool {
	return identifierRegexp.MatchString(s)
}

func isCollectionSegment(s string) bool {
	return collectionRegexp.MatchString(s)
}

func collectSingletonPatterns(m protoreflect.MessageDescriptor, resourceType string) map[string]bool {
	patterns := map[string]bool{}
	add := func(typ string, pats []string) {
		if _, _, ok := utils.SplitResourceTypeName(typ); !ok || typ == resourceType {
			return
		}
		for _, pat := range pats {
			if utils.IsSingletonResourcePattern(pat) {
				if plain := normalizePattern(strings.Split(pat, "/")); plain != "" {
					patterns[plain] = true
				}
			}
		}
	}
	for _, fd := range utils.GetAllDependencies(m.ParentFile()) {
		for _, rd := range utils.GetResourceDefinitions(fd) {
			add(rd.GetType(), rd.GetPattern())
		}
		for _, msg := range lint.GetAllMessages(fd) {
			if rd := utils.GetResource(msg); rd != nil {
				add(rd.GetType(), rd.GetPattern())
			}
		}
	}
	return patterns
}

func normalizePattern(components []string) string {
	plain := make([]string, len(components))
	for i, c := range components {
		switch {
		case isIdentifier(c):
			plain[i] = "*"
		case isCollectionSegment(c):
			plain[i] = c
		default:
			return ""
		}
	}
	return strings.Join(plain, "/")
}
