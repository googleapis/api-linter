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
	"testing"

	"github.com/googleapis/api-linter/v2/rules/internal/testutils"
)

func TestResourceNameComponentsAlternate(t *testing.T) {
	for _, test := range []struct {
		name     string
		Pattern  string
		problems testutils.Problems
	}{
		{"Valid", "author/{author}/books/{book}", testutils.Problems{}},
		{"ValidSingleton", "user/{user}/config", testutils.Problems{}},
		{"InvalidDoubleCollection", "author/books/{book}", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidDoubleIdentifier", "books/{author}/{book}", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidPrefixedSingleVariable", "nonCollectionPrefix/projects/{project}", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidPrefixedChildCollection", "nonCollectionPrefix/projects/{project}/locations/{location}", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidPrefixedSingleton", "nonCollectionPrefix/projects/{project}/config", testutils.Problems{{Message: "must alternate"}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := testutils.ParseProto3Tmpl(t, `
			import "google/api/resource.proto";
			message Book {
				option (google.api.resource) = {
					type: "library.googleapis.com/Book"
					pattern: "{{ .Pattern }}"
				};
				string name = 1;
			}
		`, test)
			m := f.Messages().Get(0)
			if diff := test.problems.SetDescriptor(m).Diff(resourceNameComponentsAlternate.Lint(f)); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestResourceNameComponentsAlternateSingletonParent(t *testing.T) {
	for _, test := range []struct {
		name          string
		ParentPattern string
		BookPattern   string
		problems      testutils.Problems
	}{
		{"ValidOrdinarySibling", "users/{user}/library", "users/{user}/books/{book}", testutils.Problems{}},
		{"ValidChild", "users/{user}/library", "users/{user}/library/books/{book}", testutils.Problems{}},
		{"ValidGrandchild", "users/{user}/library", "users/{user}/library/books/{book}/chapters/{chapter}", testutils.Problems{}},
		{"ValidLowerCamelCase", "users/{user}/library", "users/{user}/library/readingLists/{reading_list}/bookChapters/{book_chapter}", testutils.Problems{}},
		{"ValidSnakeCaseStyleSeparated", "users/{user}/library", "users/{user}/library/book_shelves/{book_shelf}/book_chapters/{book_chapter}", testutils.Problems{}},
		{"ValidSingletonChild", "users/{user}/library", "users/{user}/library/settings", testutils.Problems{}},
		{"ValidGrandchildSingleton", "users/{user}/library", "users/{user}/library/books/{book}/settings", testutils.Problems{}},
		{"ValidTopLevelSingletonChild", "config", "config/items/{item}", testutils.Problems{}},
		{"ValidDifferentVar", "users/{user}/library", "users/{owner}/library/books/{book}", testutils.Problems{}},
		{"InvalidDoubleCollectionAfterSingleton", "users/{user}/library", "users/{user}/library/shelf/books/{book}", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidDoubleIdentifierAfterSingleton", "users/{user}/library", "users/{user}/library/books/{book}/{page}", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidMalformedAfterSingleton", "users/{user}/library", "users/{user}/library/{Book}", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidUppercaseAfterSingleton", "users/{user}/library", "users/{user}/library/Books/{book}", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidTrailingSlashAfterSingleton", "users/{user}/library", "users/{user}/library/", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidWildcardAfterSingleton", "users/{user}/library", "users/{user}/library/*/{book}", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidSpaceInCollectionAfterSingleton", "users/{user}/library", "users/{user}/library/book shelves/{book}", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidLeadingSpaceAfterSingleton", "users/{user}/library", "users/{user}/library/ books/{book}", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidDotAfterSingleton", "users/{user}/library", "users/{user}/library/./{book}", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidQueryAfterSingleton", "users/{user}/library", "users/{user}/library/books?view=full/{book}", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidVerbAfterSingleton", "users/{user}/library", "users/{user}/library/books:search/{book}", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidNumericAfterSingleton", "users/{user}/library", "users/{user}/library/123/{book}", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidDescendantTrailingSlash", "users/{user}/library", "users/{user}/library/books/{book}/", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidDescendantEmptySegment", "users/{user}/library", "users/{user}/library/books/{book}//{chapter}", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidDescendantBadIdentifier", "users/{user}/library", "users/{user}/library/books/{book}/{Page}", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidDescendantBadIdentifierWithChild", "users/{user}/library", "users/{user}/library/books/{book}/{page-id}/{chapter}", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidDescendantPartialBrace", "users/{user}/library", "users/{user}/library/books/{book}/page{/{chapter}", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidDescendantWildcard", "users/{user}/library", "users/{user}/library/books/{book}/*/{chapter}", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidDescendantBlankSegment", "users/{user}/library", "users/{user}/library/books/{book}/ /{chapter}", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidDescendantSpaceInCollection", "users/{user}/library", "users/{user}/library/books/{book}/my chapters/{chapter}", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidDescendantUnicodeSpace", "users/{user}/library", "users/{user}/library/books/{book}/other\u00a0sections/{chapter}", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidDescendantDotDot", "users/{user}/library", "users/{user}/library/books/{book}/../{chapter}", testutils.Problems{{Message: `identifier. ".."`}}},
		{"InvalidDescendantFragment", "users/{user}/library", "users/{user}/library/books/{book}/sections#top/{chapter}", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidDescendantHyphen", "users/{user}/library", "users/{user}/library/books/{book}/-/{chapter}", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidDescendantPercentEncoded", "users/{user}/library", "users/{user}/library/books/{book}/sections%2Fpages/{chapter}", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidLeadingSlashPrefix", "users/{user}/library", "/users/{user}/library/books/{book}", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidNonMatchingSiblingSingleton", "users/{user}/config", "users/{user}/library/books/{book}", testutils.Problems{{Message: "must alternate"}}},
		{"InvalidNonSingletonSibling", "users/{user}/libraries/{library}", "users/{user}/libraries/books/{book}", testutils.Problems{{Message: "must alternate"}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := testutils.ParseProto3Tmpl(t, `
				import "google/api/resource.proto";
				message Library {
					option (google.api.resource) = { type: "library.googleapis.com/Library" pattern: "{{ .ParentPattern }}" };
					string name = 1;
				}
				message Book {
					option (google.api.resource) = { type: "library.googleapis.com/Book" pattern: "{{ .BookPattern }}" };
					string name = 1;
				}
			`, test)
			m := f.Messages().ByName("Book")
			if diff := test.problems.SetDescriptor(m).Diff(resourceNameComponentsAlternate.Lint(f)); diff != "" {
				t.Error(diff)
			}
		})
	}

	t.Run("InvalidSelfSingleton", func(t *testing.T) {
		f := testutils.ParseProto3String(t, `
			import "google/api/resource.proto";
			message Book {
				option (google.api.resource) = {
					type: "library.googleapis.com/Book"
					pattern: "users/{user}/library"
					pattern: "users/{user}/library/books/{book}"
				};
			}
		`)
		if diff := (testutils.Problems{{Message: "must alternate"}}).SetDescriptor(f.Messages().Get(0)).Diff(resourceNameComponentsAlternate.Lint(f)); diff != "" {
			t.Error(diff)
		}
	})

	for _, test := range []struct {
		name         string
		EntryPattern string
		problems     testutils.Problems
	}{
		{"ValidNestedSingletons", "users/{user}/library/catalog/entries/{entry}", testutils.Problems{}},
		{"InvalidNestedSingletonsDescendant", "users/{user}/library/catalog/entries/{entry}/", testutils.Problems{{Message: "must alternate"}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := testutils.ParseProto3Tmpl(t, `
				import "google/api/resource.proto";
				message Library {
					option (google.api.resource) = { type: "library.googleapis.com/Library" pattern: "users/{user}/library" };
				}
				message Catalog {
					option (google.api.resource) = { type: "library.googleapis.com/Catalog" pattern: "users/{user}/library/catalog" };
				}
				message Entry {
					option (google.api.resource) = { type: "library.googleapis.com/Entry" pattern: "{{ .EntryPattern }}" };
				}
			`, test)
			if diff := test.problems.SetDescriptor(f.Messages().ByName("Entry")).Diff(resourceNameComponentsAlternate.Lint(f)); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestResourceNameComponentsAlternateImportedSingletonParent(t *testing.T) {
	for _, test := range []struct {
		name     string
		DepProto string
		problems testutils.Problems
	}{
		{"ImportedMessageSingleton", `message Library { option (google.api.resource) = { type: "library.googleapis.com/Library" pattern: "users/{user}/library" }; }`, testutils.Problems{}},
		{"ImportedResourceDefinition", `option (google.api.resource_definition) = { type: "library.googleapis.com/Library" pattern: "users/{user}/library" };`, testutils.Problems{}},
		{"InvalidUntypedImportedMessage", `message Library { option (google.api.resource) = { pattern: "users/{user}/library" }; }`, testutils.Problems{{Message: "must alternate"}}},
		{"InvalidUntypedImportedResourceDefinition", `option (google.api.resource_definition) = { pattern: "users/{user}/library" };`, testutils.Problems{{Message: "must alternate"}}},
		{"InvalidMalformedTypeImportedResourceDefinition", `option (google.api.resource_definition) = { type: "Library" pattern: "users/{user}/library" };`, testutils.Problems{{Message: "must alternate"}}},
		{"InvalidSameTypeImportedResourceDefinition", `option (google.api.resource_definition) = { type: "library.googleapis.com/Book" pattern: "users/{user}/library" };`, testutils.Problems{{Message: "must alternate"}}},
		{"InvalidMalformedImportedWildcard", `option (google.api.resource_definition) = { type: "library.googleapis.com/Library" pattern: "users/*/library" };`, testutils.Problems{{Message: "must alternate"}}},
		{"InvalidMalformedImportedSlashVar", `option (google.api.resource_definition) = { type: "library.googleapis.com/Library" pattern: "users/{a/b}/library" };`, testutils.Problems{{Message: "must alternate"}}},
		{"InvalidNonMatchingImported", `message Config { option (google.api.resource) = { type: "library.googleapis.com/Config" pattern: "users/{user}/config" }; }`, testutils.Problems{{Message: "must alternate"}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := testutils.ParseProto3Tmpls(t, map[string]string{
				"dep.proto": `import "google/api/resource.proto"; {{ .DepProto }}`,
				"book.proto": `
					import "google/api/resource.proto";
					import "dep.proto";
					message Book {
						option (google.api.resource) = { type: "library.googleapis.com/Book" pattern: "users/{user}/library/books/{book}" };
					}
				`,
			}, test)["book.proto"]
			if diff := test.problems.SetDescriptor(f.Messages().ByName("Book")).Diff(resourceNameComponentsAlternate.Lint(f)); diff != "" {
				t.Error(diff)
			}
		})
	}
}
