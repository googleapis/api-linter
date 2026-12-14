// Copyright 2019 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// 		https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestLocationFoundWithoutSourceInfo_Fixed(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "test-source-location")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	outPath := filepath.Join(tempDir, "lint-output.yaml")

	args := []string{
		"--descriptor-set-in=internal/testdata/source_location.protoset",
		"--disable-rule", "all",
		"--enable-rule", "core::0140::lower-snake",
		"-o", outPath,
		"internal/testdata/source_location.proto",
	}

	// We run the CLI. We don't check the error because we care about the output content.
	_ = runCLI(args)

	outBytes, readErr := os.ReadFile(outPath)
	if readErr != nil {
		t.Fatalf("Failed to read linter output file: %v", readErr)
	}
	output := string(outBytes)

	// Assert that the output contains the correct line number.
	expectedOutput := "line_number: 7"
	if !strings.Contains(output, expectedOutput) {
		t.Fatalf("Fix failed. Expected output to contain %q, but it didn't.\nOutput:\n%s", expectedOutput, output)
	}

	t.Log("Successfully verified the fix. Linter reports location on the correct line.")
}

// Each case must be positive when the rule in test
// is enabled. It must also contain a "disable-me-here"
// comment at the place where you want the rule to be
// disabled.
var testCases = []struct {
	testName, rule, proto string
}{
	{
		testName: "GetRequestMessage",
		rule:     "core::0131::request-message-name",
		proto: `
		syntax = "proto3";

		service Library {
			// disable-me-here
			rpc GetBook(Book) returns (Book);
		}

		message Book {}
		`,
	},
	{
		testName: "PackageVersion",
		rule:     "core::0215::versioned-packages",
		proto: `
		syntax = "proto3";

		// disable-me-here
		package google.test;

		message Test {}
		`,
	},
	{
		testName: "FieldNames",
		rule:     "core::0140::lower-snake",
		proto: `
				syntax = "proto3";
				import "dummy.proto";
				message Test {
					// disable-me-here
					string badName = 1;
					dummy.Dummy dummy = 2;
				}
			`,
	},
}

func TestRules_EnabledByDefault(t *testing.T) {
	for _, test := range testCases {
		t.Run(test.testName, func(t *testing.T) {
			proto := test.proto
			result := runLinter(t, proto, "")
			if !strings.Contains(result, test.rule) {
				t.Errorf("rule %q should be enabled by default", test.rule)
			}
		})
	}
}

func TestRules_DisabledByFileComments(t *testing.T) {
	for _, test := range testCases {
		t.Run(test.testName, func(t *testing.T) {
			disableInFile := fmt.Sprintf("// (-- api-linter: %s=disabled --)", test.rule)
			proto := disableInFile + "\n" + test.proto
			result := runLinter(t, proto, "")
			if strings.Contains(result, test.rule) {
				t.Errorf("rule %q should be disabled by file comments", test.rule)
			}
		})
	}
}

func TestRules_DisabledByInlineComments(t *testing.T) {
	testConfigurations := []struct {
		suffix       string
		appendArgs   []string
		wantDisabled bool
	}{
		{
			suffix:       "WithIgnoreCommentDisablesTrue",
			appendArgs:   []string{"--ignore-comment-disables=true"},
			wantDisabled: false,
		},
		{
			suffix:       "WithIgnoreCommentDisablesFalse",
			appendArgs:   []string{"--ignore-comment-disables=false"},
			wantDisabled: true,
		},
		{
			suffix:       "WithNoFlags",
			appendArgs:   []string{},
			wantDisabled: true,
		},
	}

	for _, test := range testCases {
		for _, testConfig := range testConfigurations {
			t.Run(test.testName+testConfig.suffix, func(t *testing.T) {
				disableInline := fmt.Sprintf("(-- api-linter: %s=disabled --)", test.rule)
				proto := strings.ReplaceAll(test.proto, "disable-me-here", disableInline)
				_, result := runLinterWithFailureStatus(t, proto, "", testConfig.appendArgs)
				isDisabled := !strings.Contains(result, test.rule)
				if isDisabled != testConfig.wantDisabled {
					t.Errorf("want %q disabled by in-line comments to be %v with flags %v, got %v", test.rule, testConfig.wantDisabled, testConfig.appendArgs, isDisabled)
				}
			})
		}
	}
}

func TestRules_DisabledByConfig(t *testing.T) {
	config := `
	[
		{
			"disabled_rules": ["replace-me-here"]
		}
	]
	`

	for _, test := range testCases {
		t.Run(test.testName, func(t *testing.T) {
			c := strings.ReplaceAll(config, "replace-me-here", test.rule)
			result := runLinter(t, test.proto, c)
			if strings.Contains(result, test.rule) {
				t.Errorf("rule %q should be disabled by the user config: %q", test.rule, c)
			}
		})
	}
}

func TestBuildErrors(t *testing.T) {
	expected := []string{
		"internal/testdata/build_errors.proto:8:1:",
		"internal/testdata/build_errors.proto:13:1:",
	}
	err := runCLI([]string{"internal/testdata/build_errors.proto"})
	if err == nil {
		t.Fatal("expected build error for build_errors.proto")
	}
	actual := err.Error()
	actualLines := strings.Split(strings.TrimSpace(actual), "\n")
	for idx, line := range actualLines {
		if idx := strings.IndexByte(line, ' '); idx > -1 {
			line = line[:idx]
		}
		actualLines[idx] = line
	}
	if diff := cmp.Diff(expected, actualLines); diff != "" {
		t.Fatalf("unexpected errors: diff (-want +got):\n%s", diff)
	}
}

func TestMultipleFilesFromParentDir(t *testing.T) {
	// This test addresses a previously found bug:
	// https://github.com/googleapis/api-linter/v2/issues/1465

	projDir, err := os.MkdirTemp("", "proj")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(projDir)

	// Create the subdirectory for protos.
	protoDir := filepath.Join(projDir, "grandparent", "parent")
	if err := os.MkdirAll(protoDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Write the proto files.
	// a.proto imports b.proto.
	if err := writeFile(filepath.Join(protoDir, "a.proto"), `
		syntax = "proto3";
		package parent;
		import "parent/b.proto";
		message A {
			B b_field = 1;
		}
	`); err != nil {
		t.Fatal(err)
	}

	if err := writeFile(filepath.Join(protoDir, "b.proto"), `
		syntax = "proto3";
		package parent;
		message B {}
	`); err != nil {
		t.Fatal(err)
	}

	// Change the working directory to the project root.
	oldWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(projDir); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(oldWD) }()

	args := []string{
		"-I", "grandparent",
		filepath.Join("grandparent", "parent", "a.proto"),
		filepath.Join("grandparent", "parent", "b.proto"),
	}

	err = runCLI(args)

	if err != nil && !errors.Is(err, ExitForLintFailure) {
		if strings.Contains(err.Error(), "already defined") {
			t.Errorf("Linter failed with unexpected 'symbol already defined' error: %v", err)
		} else {
			t.Fatalf("Linter failed with unexpected error: %v", err)
		}
	}
}

func TestImportFromAnotherRoot(t *testing.T) {
	// This test case is based on a scenario described in:
	// https://github.com/googleapis/api-linter/pull/1519
	//
	// It checks that the linter can correctly resolve imports when
	// one import is in a directory provided by `-I` and another
	// is relative to the working directory. i.e.
	//
	// .
	// ├── api
	// │   ├── common
	// │   │   └── common.proto
	// │   └── v1
	// │       └── test.proto
	// └── third_party
	//     └── google
	//         └── api
	//             └── field_behavior.proto

	projDir, err := os.MkdirTemp("", "proj")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(projDir)

	// Create the subdirectory for protos.
	apiV1Dir := filepath.Join(projDir, "api", "v1")
	if err := os.MkdirAll(apiV1Dir, 0755); err != nil {
		t.Fatal(err)
	}
	apiCommonDir := filepath.Join(projDir, "api", "common")
	if err := os.MkdirAll(apiCommonDir, 0755); err != nil {
		t.Fatal(err)
	}
	thirdPartyDir := filepath.Join(projDir, "third_party", "other", "api")
	if err := os.MkdirAll(thirdPartyDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Write the proto files.
	if err := writeFile(filepath.Join(apiV1Dir, "test.proto"), `
		syntax = "proto3";

		package api.v1;

		import "other/api/useful.proto";
		import "api/common/common.proto";

		message Test {
		  other.api.Bar bar = 1;
		  api.common.Foo foo = 2;
		}
	`); err != nil {
		t.Fatal(err)
	}

	if err := writeFile(filepath.Join(apiCommonDir, "common.proto"), `
		syntax = "proto3";

		package api.common;

		message Foo {}
	`); err != nil {
		t.Fatal(err)
	}

	if err := writeFile(filepath.Join(thirdPartyDir, "useful.proto"), `
		syntax = "proto3";

		package other.api;

		message Bar{}
	`); err != nil {
		t.Fatal(err)
	}

	// Change the working directory to the project root.
	oldWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(projDir); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(oldWD) }()

	args := []string{
		"-I", "third_party",
		filepath.Join("api", "v1", "test.proto"),
	}

	err = runCLI(args)

	if err != nil && !errors.Is(err, ExitForLintFailure) {
		if strings.Contains(err.Error(), "not found") {
			t.Errorf("Linter failed with unexpected 'file not found' error: %v", err)
		} else {
			t.Fatalf("Linter failed with unexpected error: %v", err)
		}
	}
}

func TestGitHubAnnotationsResolveSourcePaths(t *testing.T) {
	const protoName = "package/v1/some_file.proto"
	const source = `syntax = "proto3"; package example.v1; message Item { string badName = 1; }`

	tests := []struct {
		name   string
		format string
		roots  []string
		cwd    bool
		input  string
		want   string
	}{
		{name: "nested file", format: "github", roots: []string{"proto"}, input: protoName, want: "proto/" + protoName},
		{name: "multiple roots", format: "GitHub", roots: []string{"missing", "other", "proto"}, input: protoName, want: "other/" + protoName},
		{name: "cwd takes precedence", format: "github", roots: []string{"proto"}, cwd: true, input: protoName, want: protoName},
		{name: "explicit path", format: "github", roots: []string{"proto"}, input: "proto/" + protoName, want: "proto/" + protoName},
		{name: "json unchanged", format: "json", roots: []string{"proto"}, input: protoName, want: protoName},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			paths := []string{filepath.Join("proto", protoName), filepath.Join("other", protoName)}
			if tt.cwd {
				paths = append(paths, protoName)
			}
			for _, path := range paths {
				if err := writeFile(path, source); err != nil {
					t.Fatal(err)
				}
			}

			args := []string{"--disable-rule=all", "--enable-rule=core::0140::lower-snake", "--output-format=" + tt.format, "-o", "output"}
			for _, root := range tt.roots {
				args = append(args, "--proto-path", root)
			}
			if err := runCLI(append(args, tt.input)); err != nil {
				t.Fatal(err)
			}
			out, err := os.ReadFile("output")
			if err != nil {
				t.Fatal(err)
			}
			if tt.format == "json" {
				want := fmt.Sprintf(`"file_path":%q`, tt.want)
				if !strings.Contains(string(out), want) {
					t.Errorf("JSON output = %s, want filename %s", out, want)
				}
				return
			}
			want := "::error file=" + tt.want + ","
			if !strings.HasPrefix(string(out), want) {
				t.Errorf("annotation = %s, want prefix %q", out, want)
			}
		})
	}
}

func TestGitHubAnnotationsKeepDescriptorOnlyPaths(t *testing.T) {
	const protoName = "internal/testdata/source_location.proto"
	descriptorSet, err := filepath.Abs("internal/testdata/source_location.protoset")
	if err != nil {
		t.Fatal(err)
	}
	for _, skipCompilation := range []bool{false, true} {
		t.Run(fmt.Sprintf("skip compilation = %t", skipCompilation), func(t *testing.T) {
			t.Chdir(t.TempDir())
			args := []string{"--disable-rule=all", "--enable-rule=core::0140::lower-snake", "--output-format=github", "-o", "output", "--descriptor-set-in", descriptorSet}
			if skipCompilation {
				// A file at an import root is irrelevant when the CLI uses only a descriptor set.
				if err := writeFile(filepath.Join("proto", protoName), ""); err != nil {
					t.Fatal(err)
				}
				args = append(args, "--skip-compilation", "--proto-path", "proto")
			}
			if err := runCLI(append(args, protoName)); err != nil {
				t.Fatal(err)
			}
			out, err := os.ReadFile("output")
			if err != nil {
				t.Fatal(err)
			}
			want := "::error file=" + protoName + ","
			if !strings.HasPrefix(string(out), want) {
				t.Errorf("annotation = %s, want prefix %q", out, want)
			}
		})
	}
}

func TestExitStatusForLintFailure(t *testing.T) {
	type testCase struct{ testName, rule, proto string }
	failCase := testCase{
		testName: "GetRequestMessage",
		rule:     "core::0131::request-message-name",
		proto: `
		syntax = "proto3";

		service Library {
			// disable-me-here
			rpc GetBook(Book) returns (Book);
		}

		message Book {}
		`,
	}
	// checks lint failure = true when lint problems found
	t.Run(failCase.testName+"ReturnsFailure", func(t *testing.T) {
		lintFailureStatus, result := runLinterWithFailureStatus(t, failCase.proto, "", []string{"--set-exit-status"})
		if lintFailureStatus == false {
			t.Log(result)
			t.Fatalf("Expected: %v Actual: %v", true, lintFailureStatus)
		}
	})

	// checks lint failure = false when no problems found
	t.Run(failCase.testName+"ReturnsNoFailure", func(t *testing.T) {
		disableAll := `[ { "disabled_rules": [ "all" ] } ]`
		lintFailureStatus, result := runLinterWithFailureStatus(t, failCase.proto, disableAll, []string{"--set-exit-status"})
		if lintFailureStatus {
			t.Log(result)
		}
		if lintFailureStatus == true {
			t.Fatalf("Expected: %v Actual: %v", false, lintFailureStatus)
		}
	})

	// checks lint failure = false when lint problems found but --set-exit-status not set
	for _, test := range testCases {
		t.Run(test.testName, func(t *testing.T) {
			proto := test.proto
			lintFailureStatus, result := runLinterWithFailureStatus(t, proto, "", []string{})
			expected := result == ""
			if lintFailureStatus != expected {
				t.Fatalf("Expected: %v Actual: %v", expected, lintFailureStatus)
			}
		})
	}
}

func runLinter(t *testing.T, protoContent, configContent string) string {
	_, result := runLinterWithFailureStatus(t, protoContent, configContent, []string{})
	return result
}

func runLinterWithFailureStatus(t *testing.T, protoContent, configContent string, appendArgs []string) (bool, string) {
	tempDir, err := os.MkdirTemp("", "test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	// Prepare command line flags.
	args := []string{}
	// Add a flag for the linter config file if the provided
	// config content is not empty.
	if configContent != "" {
		configFileName := "test_config.json"
		configFilePath := filepath.Join(tempDir, configFileName)
		if err := writeFile(configFilePath, configContent); err != nil {
			t.Fatal(err)
		}
		args = append(args, fmt.Sprintf("--config=%s", configFilePath))
	}
	// Add a flag for the output path.
	outPath := filepath.Join(tempDir, "test.out")
	args = append(args, fmt.Sprintf("-o=%s", outPath))
	// Add the temp dir to the proto paths.
	args = append(args, fmt.Sprintf("-I=%s", tempDir))
	// Add a flag for the file descriptor set.
	args = append(args, "--descriptor-set-in=internal/testdata/dummy.protoset")
	// Write the proto file.
	protoFileName := "test.proto"
	protoFilePath := filepath.Join(tempDir, protoFileName)
	if err := writeFile(protoFilePath, protoContent); err != nil {
		t.Fatal(err)
	}
	args = append(args, protoFileName)
	args = append(args, appendArgs...)

	lintErr := runCLI(args)
	if lintErr != nil && !errors.Is(lintErr, ExitForLintFailure) {
		t.Fatal(lintErr)
	}

	out, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	return errors.Is(lintErr, ExitForLintFailure), string(out)
}

func writeFile(path, content string) error {
	if path == "" {
		return nil
	}
	err := os.MkdirAll(filepath.Dir(path), os.ModePerm)
	if err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

func TestDeduplicatesRepeatedDescriptors_DescriptorSets(t *testing.T) {
	args := []string{
		"--descriptor-set-in", "internal/testdata/a.protoset",
		"--descriptor-set-in", "internal/testdata/b.protoset",
		"a.proto",
		"b.proto",
	}

	err := runCLI(args)

	if err != nil && !errors.Is(err, ExitForLintFailure) {
		if strings.Contains(err.Error(), "already defined") {
			t.Errorf("Linter failed with unexpected 'symbol already defined' error: %v", err)
		} else if strings.Contains(err.Error(), "file appears multiple times") {
			t.Errorf("Linter failed with unexpected 'file appears multiple times' error: %v", err)
		} else {
			t.Fatalf("Linter failed with unexpected error: %v", err)
		}
	}
}

func TestLintSourceWithoutDescriptorSet(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "test-source-no-desc")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	protoFileName := "simple.proto"
	protoFilePath := filepath.Join(tempDir, protoFileName)
	content := `syntax = "proto3"; package test; message Simple {}`
	if err := os.WriteFile(protoFilePath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	// Run without --descriptor-set-in
	args := []string{
		"-I", tempDir,
		protoFileName,
	}

	// Should succeed without error (and definitely no panic)
	if err := runCLI(args); err != nil {
		t.Fatalf("runCLI() unexpected error: %v", err)
	}
}

func TestSkipCompilation_Success(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{
			name: "SingleFile",
			args: []string{
				"--descriptor-set-in=internal/testdata/dummy.protoset",
				"--skip-compilation",
				"dummy.proto",
			},
		},
		{
			name: "MultipleDescriptorSets",
			args: []string{
				"--descriptor-set-in=internal/testdata/a.protoset",
				"--descriptor-set-in=internal/testdata/dummy.protoset",
				"--skip-compilation",
				"a.proto",
				"dummy.proto",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := runCLI(tc.args)
			if err != nil && !errors.Is(err, ExitForLintFailure) {
				t.Errorf("runCLI() unexpected error: %v", err)
			}
		})
	}
}

func TestSkipCompilation_Errors(t *testing.T) {
	tests := []struct {
		name          string
		args          []string
		wantErrString string
	}{
		{
			name: "NoFileToLint",
			args: []string{
				"--descriptor-set-in=internal/testdata/dummy.protoset",
				"--skip-compilation",
			},
			wantErrString: "no file to lint",
		},
		{
			name: "NoDescriptorSet",
			args: []string{
				"--skip-compilation",
				"dummy.proto",
			},
			wantErrString: "no descriptor set found",
		},
		{
			name: "FileNotFound",
			args: []string{
				"--descriptor-set-in=internal/testdata/dummy.protoset",
				"--skip-compilation",
				"dummy.proto",
				"missing.proto",
			},
			wantErrString: "files found in descriptors",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := runCLI(tc.args)
			if err == nil {
				t.Errorf("runCLI() expected error containing %q, got nil", tc.wantErrString)
			} else if !strings.Contains(err.Error(), tc.wantErrString) {
				t.Errorf("runCLI() expected error containing %q, got %q", tc.wantErrString, err.Error())
			}
		})
	}
}
