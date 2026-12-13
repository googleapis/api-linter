// Copyright 2021 Google LLC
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

package aip0162

import (
	"testing"

	"github.com/googleapis/api-linter/v2/rules/internal/testutils"
)

func TestRollbackResponseMessageName(t *testing.T) {
	for _, test := range []struct {
		name         string
		Method       string
		ResponseType string
		problems     testutils.Problems
	}{
		{"Valid", "RollbackBook", "BookRevision", nil},
		{"ValidResource", "RollbackBook", "Book", nil},
		{"Invalid", "RollbackBook", "RollbackBookResponse", testutils.Problems{{Suggestion: "BookRevision"}}},
		{"Irrelevant", "AcquireBook", "PurgeBooksResponse", nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := testutils.ParseProto3Tmpl(t, `
				service Library {
					rpc {{.Method}}(RollbackBookRequest) returns ({{.ResponseType}});
				}
				message RollbackBookRequest {}
				message {{.ResponseType}} {}
			`, test)
			m := f.Services().Get(0).Methods().Get(0)
			if diff := test.problems.SetDescriptor(m).Diff(rollbackResponseMessageName.Lint(f)); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestRollbackOperationResponse(t *testing.T) {
	for _, test := range []struct {
		name         string
		Method       string
		ResponseType string
		problems     testutils.Problems
	}{
		{"Valid", "RollbackBook", "BookRevision", nil},
		{"ValidResource", "RollbackBook", "Book", nil},
		{"Invalid", "RollbackBook", "RollbackBookResponse", testutils.Problems{{Message: "BookRevision"}}},
		{"Irrelevant", "AcquireBook", "PurgeBooksResponse", nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := testutils.ParseProto3Tmpl(t, `
				import "google/longrunning/operations.proto";
				service Library {
					rpc {{.Method}}(RollbackBookRequest) returns (google.longrunning.Operation) {
						option (google.longrunning.operation_info) = {
							response_type: "{{.ResponseType}}"
							metadata_type: "OperationMetadata"
						};
					}
				}
				message RollbackBookRequest {}
				message OperationMetadata {}
				message {{.ResponseType}} {}
			`, test)
			m := f.Services().Get(0).Methods().Get(0)
			if diff := test.problems.SetDescriptor(m).Diff(rollbackResponseMessageName.Lint(f)); diff != "" {
				t.Error(diff)
			}
		})
	}
}
