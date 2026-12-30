/*
Copyright 2019 Google LLC

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    https://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package edit

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/bazel-contrib/buildtools/v10/build"
	"github.com/google/go-cmp/cmp"
)

var removeCommentTests = []struct {
	args      []string
	buildFile string
	expected  string
}{
	{[]string{},
		`# comment
	foo(
		name = "foo",
	)`,
		`foo(
    name = "foo",
)`,
	},
	{[]string{
		"name",
	},
		`foo(
		# comment
		name = "foo",
	)`,
		`foo(
    name = "foo",
)`,
	},
	{[]string{
		"name",
	},
		`foo(
		name = "foo"  # comment,
	)`,
		`foo(
    name = "foo",
)`,
	},
	{[]string{
		"deps", "bar",
	},
		`foo(
		name = "foo",
		deps = [
				# comment
				"bar",
				"baz",
		],
	)`,
		`foo(
    name = "foo",
    deps = [
        "bar",
        "baz",
    ],
)`,
	},
	{[]string{
		"deps", "bar",
	},
		`foo(
		name = "foo",
		deps = [
				"bar",  # comment
				"baz",
		],
	)`,
		`foo(
    name = "foo",
    deps = [
        "bar",
        "baz",
    ],
)`,
	},
}

func TestCmdRemoveComment(t *testing.T) {
	for i, tt := range removeCommentTests {
		bld, err := build.Parse("BUILD", []byte(tt.buildFile))
		if err != nil {
			t.Error(err)
			continue
		}
		rl := bld.Rules("foo")[0]
		env := CmdEnvironment{
			File: bld,
			Rule: rl,
			Args: tt.args,
		}
		bld, _ = cmdRemoveComment(NewOpts(), env)
		got := strings.TrimSpace(string(build.Format(bld)))
		if got != tt.expected {
			t.Errorf("cmdRemoveComment(%d):\ngot:\n%s\nexpected:\n%s", i, got, tt.expected)
		}
	}
}

func TestCmdComment(t *testing.T) {
	var tests = []struct {
		name      string
		args      []string
		buildFile string
		want      string
	}{
		{
			name: "adds_comment_to_rule_call",
			args: []string{"New Comment"},
			buildFile: `foo(
    name = "foo",
)`,
			want: `# New Comment
foo(
    name = "foo",
)`,
		}, {
			name: "adds_comment_to_single_line_attribute",
			args: []string{"deps", "New Comment"},
			buildFile: `foo(
    name = "foo",
    deps = ["//some/dep"],
)`,
			want: `foo(
    name = "foo",
    deps = ["//some/dep"],  # New Comment
)`,
		}, {
			name: "adds_multiline_comment_to_single_line_attribute",
			args: []string{"deps", "New Comment\nWith Multiple Lines"},
			buildFile: `foo(
    name = "foo",
    deps = ["//some/dep"],
)`,
			want: `foo(
    name = "foo",
    # New Comment
    # With Multiple Lines
    deps = ["//some/dep"],
)`,
		}, {
			name: "adds_comment_to_multiline_attribute",
			args: []string{"deps", "New Comment"},
			buildFile: `foo(
    name = "foo",
    deps = [
	    "//some/dep",
	    "//some/other/dep",
    ],
)`,
			want: `foo(
    name = "foo",
    # New Comment
    deps = [
        "//some/dep",
        "//some/other/dep",
    ],
)`,
		}, {
			name: "adds_comment_to_element_in_list",
			args: []string{"deps", "//some/other/dep", "New Comment"},
			buildFile: `foo(
    name = "foo",
    deps = [
	    "//some/dep",
	    "//some/other/dep",
    ],
)`,
			want: `foo(
    name = "foo",
    deps = [
        "//some/dep",
        "//some/other/dep",  # New Comment
    ],
)`,
		}, {
			name: "adds_multiline_comment_to_element_in_list",
			args: []string{"deps", "//some/other/dep", "New Comment\nWith Multiple Lines"},
			buildFile: `foo(
    name = "foo",
    deps = [
	    "//some/dep",
	    "//some/other/dep",
    ],
)`,
			want: `foo(
    name = "foo",
    deps = [
        "//some/dep",
        # New Comment
        # With Multiple Lines
        "//some/other/dep",
    ],
)`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bld, err := build.Parse("BUILD", []byte(tc.buildFile))
			if err != nil {
				t.Error(err)
			}
			rl := bld.Rules("foo")[0]
			env := CmdEnvironment{
				File: bld,
				Rule: rl,
				Args: tc.args,
			}
			bld, _ = cmdComment(NewOpts(), env)
			got := strings.TrimSpace(string(build.Format(bld)))
			if diff := cmp.Diff(got, tc.want); diff != "" {
				t.Fatalf("cmdComment returned unexpected diff %s", diff)
			}
		})
	}
}

type targetExpressionToBuildFilesTestCase struct {
	rootDir, target string
	buildFiles      []string
}

func setupTestTmpWorkspace(t *testing.T, buildFileName string) (tmp string) {
	tmp, err := os.MkdirTemp("", "")
	if err != nil {
		t.Fatal(err)
	}

	// On MacOS "/tmp" is a symlink to "/private/tmp". Resolve it to make the testing easier
	tmp, err = filepath.EvalSymlinks(tmp)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(filepath.Join(tmp, "a", "b"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(tmp, "a", "c"), 0755); err != nil {
		t.Fatal(err)
	}
	// Create additional directories that will be ignored
	if err := os.MkdirAll(filepath.Join(tmp, "ignored"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(tmp, "a", "ignored"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "WORKSPACE"), nil, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, buildFileName), nil, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "a", buildFileName), nil, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "a", "b", buildFileName), nil, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "a", "c", buildFileName), nil, 0755); err != nil {
		t.Fatal(err)
	}
	// Create BUILD files in ignored directories to verify they're skipped
	if err := os.WriteFile(filepath.Join(tmp, "ignored", buildFileName), nil, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "a", "ignored", buildFileName), nil, 0755); err != nil {
		t.Fatal(err)
	}

	// Create .bazelignore file with paths to ignore
	bazelignoreContent := []byte("# Ignore these directories\nignored\na/ignored/\n")
	if err := os.WriteFile(filepath.Join(tmp, ".bazelignore"), bazelignoreContent, 0644); err != nil {
		t.Fatal(err)
	}

	return
}

func runTestTargetExpressionToBuildFiles(t *testing.T, buildFileName string) {
	tmp := setupTestTmpWorkspace(t, buildFileName)
	defer os.RemoveAll(tmp)

	for _, tc := range []targetExpressionToBuildFilesTestCase{
		{tmp, "//", []string{filepath.Join(tmp, buildFileName)}},
		{tmp, "//:foo", []string{filepath.Join(tmp, buildFileName)}},
		{tmp, "//a", []string{filepath.Join(tmp, "a", buildFileName)}},
		{tmp, "//a:foo", []string{filepath.Join(tmp, "a", buildFileName)}},
		{tmp, "//a/b", []string{filepath.Join(tmp, "a", "b", buildFileName)}},
		{tmp, "//a/b:foo", []string{filepath.Join(tmp, "a", "b", buildFileName)}},
		{tmp, "//...", []string{filepath.Join(tmp, buildFileName), filepath.Join(tmp, "a", buildFileName), filepath.Join(tmp, "a", "b", buildFileName), filepath.Join(tmp, "a", "c", buildFileName)}},
		{tmp, "//a/...", []string{filepath.Join(tmp, "a", buildFileName), filepath.Join(tmp, "a", "b", buildFileName), filepath.Join(tmp, "a", "c", buildFileName)}},
		{tmp, "//a/b/...", []string{filepath.Join(tmp, "a", "b", buildFileName)}},
		{tmp, "//a/c/...", []string{filepath.Join(tmp, "a", "c", buildFileName)}},
		{tmp, "//a/c/...:foo", []string{filepath.Join(tmp, "a", "c", buildFileName)}},
		{"", "...:foo", []string{filepath.Join(tmp, buildFileName), filepath.Join(tmp, "a", buildFileName), filepath.Join(tmp, "a", "b", buildFileName), filepath.Join(tmp, "a", "c", buildFileName)}},
	} {
		if tc.rootDir == "" {
			cwd, err := os.Getwd()
			if err != nil {
				t.Fatal(err)
			}
			// buildozer should be able to find the WORKSPACE file in the current wd
			if err := os.Chdir(tmp); err != nil {
				t.Fatal(err)
			}
			defer os.Chdir(cwd)
		}

		buildFiles, err := targetExpressionToBuildFiles(tc.rootDir, tc.target, true)
		if err != nil {
			t.Fatalf("targetExpressionToBuildFiles(%q, %q) unexpected error: %v", tc.rootDir, tc.target, err)
		}
		expectedBuildFilesMap := make(map[string]bool)
		buildFilesMap := make(map[string]bool)
		for _, buildFile := range buildFiles {
			buildFilesMap[buildFile] = true
		}
		for _, buildFile := range tc.buildFiles {
			expectedBuildFilesMap[buildFile] = true
		}
		if !reflect.DeepEqual(expectedBuildFilesMap, buildFilesMap) {
			t.Errorf("TargetExpressionToBuildFiles(%q, %q) = %q want %q", tc.rootDir, tc.target, buildFiles, tc.buildFiles)
		}
	}
}

func TestTargetExpressionToBuildFiles(t *testing.T) {
	for _, buildFileName := range BuildFileNames {
		runTestTargetExpressionToBuildFiles(t, buildFileName)
	}
}

func runTestAppendCommands(t *testing.T, buildFileName string) {
	tmp := setupTestTmpWorkspace(t, buildFileName)
	defer os.RemoveAll(tmp)

	for _, tc := range []targetExpressionToBuildFilesTestCase{
		{tmp, ".:__pkg__", []string{"./" + buildFileName}},
		{tmp, "a" + ":__pkg__", []string{"a/" + buildFileName}},
		{"", "a" + ":__pkg__", []string{"a/" + buildFileName}},
	} {
		if tc.rootDir == "" {
			cwd, err := os.Getwd()
			if err != nil {
				t.Fatal(err)
			}
			// buildozer should be able to find the WORKSPACE file in the current wd
			if err := os.Chdir(tmp); err != nil {
				t.Fatal(err)
			}
			defer os.Chdir(cwd)
		}

		commandsByFile := make(map[string][]commandsForTarget)
		opts := NewOpts()
		opts.RootDir = tc.rootDir
		appendCommands(opts, commandsByFile, tc.buildFiles)
		if len(commandsByFile) != 1 {
			t.Errorf("Expect one target after appendCommands")
		}
		for _, value := range commandsByFile {
			if value[0].target != tc.target {
				t.Errorf("appendCommands for buildfile %s yielded target %s, expected %s", tc.buildFiles, value[0].target, tc.target)
			}
		}
	}
}

func TestAppendCommands(t *testing.T) {
	for _, buildFileName := range BuildFileNames {
		runTestAppendCommands(t, buildFileName)
	}
}

func newTempWorkspace(t *testing.T, dirs, files []string) string {
	t.Helper()
	tmp, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("filepath.EvalSymlinks() failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "WORKSPACE"), nil, 0644); err != nil {
		t.Fatalf("os.WriteFile(WORKSPACE) failed: %v", err)
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(filepath.Join(tmp, filepath.FromSlash(dir)), 0755); err != nil {
			t.Fatalf("os.MkdirAll(%q) failed: %v", dir, err)
		}
	}
	for _, rel := range files {
		full := filepath.Join(tmp, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatalf("os.MkdirAll(%q) failed: %v", filepath.Dir(full), err)
		}
		if err := os.WriteFile(full, nil, 0644); err != nil {
			t.Fatalf("os.WriteFile(%q) failed: %v", rel, err)
		}
	}
	return tmp
}

func TestFindBuildFilesPrecedence(t *testing.T) {
	tests := []struct {
		name           string
		buildFileNames [3]string
		dirs           []string
		files          []string
		want           []string
	}{
		{
			name:           "build_bazel_first_all_present",
			buildFileNames: [3]string{"BUILD.bazel", "BUILD", "BUCK"},
			files:          []string{"pkg/BUILD", "pkg/BUILD.bazel", "pkg/BUCK"},
			want:           []string{"pkg/BUILD.bazel"},
		},
		{
			name:           "build_first_all_present",
			buildFileNames: [3]string{"BUILD", "BUILD.bazel", "BUCK"},
			files:          []string{"pkg/BUILD", "pkg/BUILD.bazel", "pkg/BUCK"},
			want:           []string{"pkg/BUILD"},
		},
		{
			name:           "build_bazel_first_fallback_to_second",
			buildFileNames: [3]string{"BUILD.bazel", "BUILD", "BUCK"},
			files:          []string{"pkg/BUILD", "pkg/BUCK"},
			want:           []string{"pkg/BUILD"},
		},
		{
			name:           "build_first_fallback_to_second",
			buildFileNames: [3]string{"BUILD", "BUILD.bazel", "BUCK"},
			files:          []string{"pkg/BUILD.bazel", "pkg/BUCK"},
			want:           []string{"pkg/BUILD.bazel"},
		},
		{
			name:           "fallback_non_alphabetical",
			buildFileNames: [3]string{"BUILD.bazel", "BUCK", "BUILD"},
			files:          []string{"pkg/BUILD", "pkg/BUCK"},
			want:           []string{"pkg/BUCK"},
		},
		{
			name:           "per_directory_selection_and_build_subdir",
			buildFileNames: [3]string{"BUILD.bazel", "BUILD", "BUCK"},
			dirs:           []string{"with_dir/BUILD.bazel"},
			files: []string{
				"all/BUILD",
				"all/BUILD.bazel",
				"fallback/BUILD",
				"fallback/BUCK",
				"with_dir/BUILD",
			},
			want: []string{
				"all/BUILD.bazel",
				"fallback/BUILD",
				"with_dir/BUILD",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			orig := BuildFileNames
			t.Cleanup(func() { BuildFileNames = orig })
			BuildFileNames = tc.buildFileNames

			tmp := newTempWorkspace(t, tc.dirs, tc.files)
			got := findBuildFiles(tmp, nil)

			gotCounts := make(map[string]int, len(got))
			for _, f := range got {
				gotCounts[f]++
			}
			wantCounts := make(map[string]int, len(tc.want))
			for _, rel := range tc.want {
				wantCounts[filepath.Join(tmp, filepath.FromSlash(rel))]++
			}
			if diff := cmp.Diff(wantCounts, gotCounts); diff != "" {
				t.Errorf("findBuildFiles(%q, nil) with BuildFileNames=%v, dirs=%q, files=%q mismatch (-want +got):\n%s", tmp, tc.buildFileNames, tc.dirs, tc.files, diff)
			}
		})
	}
}

func TestFindBuildFilesSymlinkPrecedence(t *testing.T) {
	tests := []struct {
		name          string
		symlinkTarget string
		want          string
	}{
		{
			name:          "symlink_to_regular_file_wins",
			symlinkTarget: "real_build",
			want:          "pkg/BUILD.bazel",
		},
		{
			name:          "symlink_to_dir_falls_back",
			symlinkTarget: "target_dir",
			want:          "pkg/BUILD",
		},
		{
			name:          "dangling_symlink_falls_back",
			symlinkTarget: "does_not_exist",
			want:          "pkg/BUILD",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			orig := BuildFileNames
			t.Cleanup(func() { BuildFileNames = orig })
			BuildFileNames = [3]string{"BUILD.bazel", "BUILD", "BUCK"}

			tmp := newTempWorkspace(t, []string{"target_dir"}, []string{"real_build", "pkg/BUILD"})
			target := filepath.Join(tmp, filepath.FromSlash(tc.symlinkTarget))
			link := filepath.Join(tmp, "pkg", "BUILD.bazel")
			if err := os.Symlink(target, link); err != nil {
				if runtime.GOOS == "windows" {
					t.Skipf("os.Symlink() unsupported: %v", err)
				}
				t.Fatalf("os.Symlink(%q, %q) failed: %v", target, link, err)
			}

			got := findBuildFiles(tmp, nil)
			want := []string{filepath.Join(tmp, filepath.FromSlash(tc.want))}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("findBuildFiles(%q, nil) with symlink -> %q mismatch (-want +got):\n%s", tmp, tc.symlinkTarget, diff)
			}
		})
	}
}

func TestAppendCommandsExplicitAndWildcard(t *testing.T) {
	tests := []struct {
		name           string
		buildFileNames [3]string
		wantFile       string
	}{
		{
			name:           "build_bazel_first",
			buildFileNames: [3]string{"BUILD.bazel", "BUILD", "BUCK"},
			wantFile:       "pkg/BUILD.bazel",
		},
		{
			name:           "build_first",
			buildFileNames: [3]string{"BUILD", "BUILD.bazel", "BUCK"},
			wantFile:       "pkg/BUILD",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			orig := BuildFileNames
			t.Cleanup(func() { BuildFileNames = orig })
			BuildFileNames = tc.buildFileNames

			tmp := newTempWorkspace(t, nil, []string{"pkg/BUILD", "pkg/BUILD.bazel"})
			opts := NewOpts()
			opts.RootDir = tmp
			commandsByFile := make(map[string][]commandsForTarget)

			explicitArgs := []string{"add deps //dep:a", "//pkg:main"}
			if err := appendCommands(opts, commandsByFile, explicitArgs); err != nil {
				t.Fatalf("explicit appendCommands(%q) failed: %v", explicitArgs, err)
			}
			wildcardArgs := []string{"add tags foo", "//...:__pkg__"}
			if err := appendCommands(opts, commandsByFile, wildcardArgs); err != nil {
				t.Fatalf("wildcard appendCommands(%q) failed: %v", wildcardArgs, err)
			}

			want := map[string][]commandsForTarget{
				filepath.Join(tmp, filepath.FromSlash(tc.wantFile)): {
					{target: "//pkg:main", commands: []command{{tokens: []string{"add", "deps", "//dep:a"}}}},
					{target: "//...:__pkg__", commands: []command{{tokens: []string{"add", "tags", "foo"}}}},
				},
			}
			if diff := cmp.Diff(want, commandsByFile, cmp.AllowUnexported(commandsForTarget{}, command{})); diff != "" {
				t.Errorf("appendCommands(%q, %q) with BuildFileNames=%v mismatch (-want +got):\n%s", explicitArgs, wildcardArgs, tc.buildFileNames, diff)
			}
		})
	}
}

var dictListAddTests = []struct {
	args      []string
	buildFile string
	expected  string
}{
	{[]string{
		"attr", "key1", "value1",
	},
		`foo(
		name = "foo",
	)`,
		`foo(
    name = "foo",
    attr = {"key1": ["value1"]},
)`,
	},
	{[]string{
		"attr", "key1", "value2",
	},
		`foo(
		name = "foo",
		attr = {"key1": ["value1"]},
	)`,
		`foo(
    name = "foo",
    attr = {"key1": [
        "value1",
        "value2",
    ]},
)`,
	},
	{[]string{
		"attr", "key1", "value1", "value2",
	},
		`foo(
		name = "foo",
	)`,
		`foo(
    name = "foo",
    attr = {"key1": [
        "value1",
        "value2",
    ]},
)`,
	},
	{[]string{
		"attr", "key2", "value2",
	},
		`foo(
		name = "foo",
		attr = {"key1": ["value1"]},
	)`,
		`foo(
    name = "foo",
    attr = {
        "key1": ["value1"],
        "key2": ["value2"],
    },
)`,
	},
	{[]string{
		"attr", "key1", "value1",
	},
		`foo(
		name = "foo",
		attr = {"key1": ["value1"]},
	)`,
		`foo(
    name = "foo",
    attr = {"key1": ["value1"]},
)`,
	},
}

func TestCmdDictListAdd(t *testing.T) {
	for i, tt := range dictListAddTests {
		bld, err := build.Parse("BUILD", []byte(tt.buildFile))
		if err != nil {
			t.Error(err)
			continue
		}
		rl := bld.Rules("foo")[0]
		env := CmdEnvironment{
			File: bld,
			Rule: rl,
			Args: tt.args,
		}
		bld, _ = cmdDictListAdd(NewOpts(), env)
		got := strings.TrimSpace(string(build.Format(bld)))
		if got != tt.expected {
			t.Errorf("cmdDictListAdd(%d):\ngot:\n%s\nexpected:\n%s", i, got, tt.expected)
		}
	}
}

var dictReplaceIfEqualTests = []struct {
	args      []string
	buildFile string
	expected  string
}{
	{[]string{
		"attr", "key1", "value1", "value2",
	},
		`foo(
		name = "foo",
		attr = {"key1": "value1"},
	)`,
		`foo(
    name = "foo",
    attr = {"key1": "value2"},
)`,
	},
	{[]string{
		"attr", "key1", "value1", "value2",
	},
		`foo(
		name = "foo",
		attr = {"key1": "x"},
	)`,
		`foo(
    name = "foo",
    attr = {"key1": "x"},
)`,
	},
	{[]string{
		"attr", "key1", "value1", "value2",
	},
		`foo(
		name = "foo",
		attr = {
      "key1": ["value1"],
			"key2": ["value2"],
	},
	)`,
		`foo(
    name = "foo",
    attr = {
			"key1": ["value1"],
			"key2": ["value2"],
    },
)`,
	},
	{[]string{
		"attr", "key1", "value1", "value2",
	},
		`foo(
		name = "foo",
		attr = {
			"key1": "value1",
			"key2": "value2",
	},
	)`,
		`foo(
		name = "foo",
		attr = {
			"key1": "value2",
			"key2": "value2",
},
)`,
	},
	{[]string{
		"attr", "key1", "value1", "value2",
	},
		`foo(
		name = "foo",
		attr = {
			"key1": "value1",
			"key2": "x",
	},
	)`,
		`foo(
    name = "foo",
    attr = {
			"key1": "value2",
			"key2": "x",
		},
)`,
	},
	{[]string{
		"attr", "*", "value1", "value2",
	},
		`foo(
		name = "foo",
		attr = {
			"key1": "value1",
			"key2": "x",
	},
	)`,
		`foo(
    name = "foo",
    attr = {
			"key1": "value2",
			"key2": "x",
		},
)`,
	},
}

func TestCmdDictReplaceIfEqual(t *testing.T) {
	for i, tt := range dictReplaceIfEqualTests {
		bld, err := build.Parse("BUILD", []byte(tt.buildFile))
		if err != nil {
			t.Error(err)
			continue
		}
		expectedBld, err := build.Parse("BUILD", []byte(tt.expected))
		if err != nil {
			t.Error(err)
			continue
		}
		rl := bld.Rules("foo")[0]
		env := CmdEnvironment{
			File: bld,
			Rule: rl,
			Args: tt.args,
		}
		bld, err = cmdDictReplaceIfEqual(NewOpts(), env)
		if err != nil {
			t.Errorf("cmdDictReplaceIfEqual(%d):\ngot error:\n%s", i, err)
		}
		got := strings.TrimSpace(string(build.Format(bld)))
		expected := strings.TrimSpace(string(build.Format(expectedBld)))
		if got != expected {
			t.Errorf("cmdDictReplaceIfEqual(%d):\ngot:\n%s\nexpected:\n%s", i, got, tt.expected)
		}
	}
}

var substituteLoadsTests = []struct {
	args      []string
	buildFile string
	expected  string
}{
	{[]string{
		"^(.*)$", "${1}",
	},
		`load("//foo:foo.bzl", "foo")`,
		`load("//foo:foo.bzl", "foo")`,
	},
	{[]string{
		"^@rules_foo//foo:defs.bzl$", "//build/rules/foo:defs.bzl",
	},
		`load("@rules_bar//bar:defs.bzl", "bar")`,
		`load("@rules_bar//bar:defs.bzl", "bar")`,
	},
	{[]string{
		"^@rules_foo//foo:defs.bzl$", "//build/rules/foo:defs.bzl",
	},
		`load("@rules_foo//foo:defs.bzl", "foo", "foo2")
load("@rules_bar//bar:defs.bzl", "bar")`,
		`load("@rules_bar//bar:defs.bzl", "bar")
load("//build/rules/foo:defs.bzl", "foo", "foo2")`,
	},
	{[]string{
		":foo.bzl$", ":defs.bzl",
	},
		`load("//foo:foo.bzl", "foo")`,
		`load("//foo:defs.bzl", "foo")`,
	},
	{[]string{
		// Keep in sync with the example in `//buildozer:README.md`.
		"^@([^/]*)//([^:].*)$", "//third_party/build_defs/${1}/${2}",
	},
		`load("@rules_foo//foo:defs.bzl", "foo", "foo2")
load("@rules_bar//bar:defs.bzl", "bar")
load("@rules_bar//:defs.bzl", legacy_bar = "bar")`,
		`load("@rules_bar//:defs.bzl", legacy_bar = "bar")
load("//third_party/build_defs/rules_bar/bar:defs.bzl", "bar")
load("//third_party/build_defs/rules_foo/foo:defs.bzl", "foo", "foo2")`,
	},
}

func TestCmdSubstituteLoad(t *testing.T) {
	for i, tt := range substituteLoadsTests {
		bld, err := build.Parse("BUILD", []byte(tt.buildFile))
		if err != nil {
			t.Error(err)
			continue
		}
		env := CmdEnvironment{
			File: bld,
			Args: tt.args,
		}
		bld, _ = cmdSubstituteLoad(NewOpts(), env)
		got := strings.TrimSpace(string(build.Format(bld)))
		if got != tt.expected {
			t.Errorf("cmdSubstituteLoad(%d):\ngot:\n%s\nexpected:\n%s", i, got, tt.expected)
		}
	}
}

func TestCmdSubstitute(t *testing.T) {
	for i, tc := range []struct {
		name      string
		args      []string
		buildFile string
		expected  string
	}{
		{
			name:      "empty_rule",
			args:      []string{"*", "^$", "x"},
			buildFile: `cc_library()`,
			expected:  `cc_library()`,
		},
		{
			name:      "known_attr",
			args:      []string{"*", "^//(.*)$", "//foo/${1}"},
			buildFile: `cc_library(deps = ["//bar/baz:quux"])`,
			expected:  `cc_library(deps = ["//foo/bar/baz:quux"])`,
		},
		{
			name:      "custom_attr",
			args:      []string{"*", "^//(.*)$", "//foo/${1}"},
			buildFile: `cc_library(my_custom_attr = "//bar/baz:quux")`,
			expected:  `cc_library(my_custom_attr = "//foo/bar/baz:quux")`,
		},
		{
			name:      "specific_rule",
			args:      []string{"deps", "^//(.*)$", "//foo/${1}"},
			buildFile: `cc_library(deps = ["//bar"], fancy_deps = ["//bar/baz:quux"])`,
			expected: `cc_library(
    fancy_deps = ["//bar/baz:quux"],
    deps = ["//foo/bar"],
)`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bld, err := build.Parse("BUILD", []byte(tc.buildFile))
			if err != nil {
				t.Error(err)
				return
			}
			env := CmdEnvironment{
				File: bld,
				Args: tc.args,
				Rule: bld.RuleAt(1),
			}
			bld, _ = cmdSubstitute(NewOpts(), env)
			got := strings.TrimSpace(string(build.Format(bld)))
			if got != tc.expected {
				t.Errorf("cmdSubstitute(%d):\ngot:\n%s\nexpected:\n%s", i, got, tc.expected)
			}
		})
	}
}

func TestCmdDictAddSet_missingColon(t *testing.T) {
	for _, tc := range []struct {
		name string
		fun  func(*Options, CmdEnvironment) (*build.File, error)
	}{
		{"dict_add", cmdDictAdd},
		{"dict_set", cmdDictSet},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bld, err := build.Parse("BUILD", []byte("rule()"))
			if err != nil {
				t.Fatal(err)
			}
			env := CmdEnvironment{
				File: bld,
				Rule: bld.RuleAt(1),
				Args: []string{"attr", "invalid"},
			}
			_, err = tc.fun(NewOpts(), env)
			if err == nil {
				t.Error("succeeded, want error")
			}
		})
	}
}

func TestCmdDictOperations(t *testing.T) {
	tests := []struct {
		name           string
		dictAddArgs    []string
		dictSetArgs    []string
		dictRemoveArgs []string
		input          string
		want           string
	}{
		{
			name:           "dict_add_set_remove",
			dictAddArgs:    []string{"dict_attr", `added_entry:new_value`},
			dictSetArgs:    []string{"dict_attr", `entry_to_change:updated_value`},
			dictRemoveArgs: []string{"dict_attr", `entry_to_remove`},
			input: strings.Join([]string{
				`rule(`,
				`  name = "rule_name",`,
				`  dict_attr = {`,
				`    "entry_to_change": "123",`,
				`    "entry_to_remove": "abc",`,
				`  },`,
				`)`,
			}, "\n"),
			want: strings.Join([]string{
				`rule(`,
				`    name = "rule_name",`,
				`    dict_attr = {`,
				`        "entry_to_change": "updated_value",`,
				`        "added_entry": "new_value",`,
				`    },`,
				`)`,
				``,
			}, "\n"),
		},
		{
			name:           "dict_add_set_remove_with_escaped_colon",
			dictAddArgs:    []string{"dict_attr", `added\:entry:new:value`},
			dictSetArgs:    []string{"dict_attr", `entry\:to_change:updated\:value`},
			dictRemoveArgs: []string{"dict_attr", `entry\:to_remove`},
			input: strings.Join([]string{
				`rule(`,
				`  name = "rule_name",`,
				`  dict_attr = {`,
				`    "entry:to_change": "123",`,
				`    "entry:to_remove": "abc",`,
				`  },`,
				`)`,
			}, "\n"),
			want: strings.Join([]string{
				`rule(`,
				`    name = "rule_name",`,
				`    dict_attr = {`,
				`        "entry:to_change": "updated:value",`,
				`        "added:entry": "new:value",`,
				`    },`,
				`)`,
				``,
			}, "\n"),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			file, err := build.Parse("BUILD", []byte(tc.input))
			if err != nil {
				t.Fatalf("build.Parse returned err: %s", err)
			}
			rule := file.RuleNamed("rule_name")
			file, err = cmdDictAdd(NewOpts(), CmdEnvironment{File: file, Rule: rule, Args: tc.dictAddArgs})
			if err != nil {
				t.Fatalf("cmdDictAdd returned err: %s", err)
			}

			file, err = cmdDictSet(NewOpts(), CmdEnvironment{File: file, Rule: rule, Args: tc.dictSetArgs})
			if err != nil {
				t.Fatalf("cmdDictSet returned err: %s", err)
			}

			file, err = cmdDictRemove(NewOpts(), CmdEnvironment{File: file, Rule: rule, Args: tc.dictRemoveArgs})
			if err != nil {
				t.Fatalf("cmdDictRemove returned err: %s", err)
			}

			got := string(build.Format(file))

			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Fatalf("dict operations returned diff -want +got %v", diff)
			}
		})
	}
}

func TestCmdSetSelect(t *testing.T) {
	for i, tc := range []struct {
		name      string
		args      []string
		buildFile string
		expected  string
	}{
		{
			name: "select_statement_doesn't_exist",
			args: []string{
				"args",                                   /* attr */
				":use_ci_timeouts", "-test.timeout=123s", /* key, value */
				":use_ci_timeouts", "-test.anotherFlag=flagValue", /* key, value */
				"//conditions:default", "-test.timeout=789s", /* key, value */
			},
			buildFile: `foo(
			name = "foo",
)`,
			expected: `foo(
    name = "foo",
    args = select({
        ":use_ci_timeouts": [
            "-test.timeout=123s",
            "-test.anotherFlag=flagValue",
        ],
        "//conditions:default": ["-test.timeout=789s"],
    }),
)`},
		{
			name: "select_statement_exists",
			args: []string{
				"args",                                   /* attr */
				":use_ci_timeouts", "-test.timeout=543s", /* key, value */
				"//conditions:default", "-test.timeout=876s", /* key, value */
			},
			buildFile: `foo(
    name = "foo",
    args = select({
        ":use_ci_timeouts": [
            "-test.timeout=123s",
            "-test.anotherFlag=flagValue",
        ],
        "//conditions:default": ["-test.timeout=789s"],
    }),
)`,
			expected: `foo(
    name = "foo",
    args = select({
        ":use_ci_timeouts": ["-test.timeout=543s"],
        "//conditions:default": ["-test.timeout=876s"],
    }),
)`},
		{
			name: "attr_exists_but_not_select",
			args: []string{
				"args",                                   /* attr */
				":use_ci_timeouts", "-test.timeout=543s", /* key, value */
				"//conditions:default", "-test.timeout=876s", /* key, value */
			},
			buildFile: `foo(
    name = "foo",
    args = ["-test.timeout=123s"],
)`,
			expected: `foo(
    name = "foo",
    args = select({
        ":use_ci_timeouts": ["-test.timeout=543s"],
        "//conditions:default": ["-test.timeout=876s"],
    }),
)`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bld, err := build.Parse("BUILD", []byte(tc.buildFile))
			if err != nil {
				t.Error(err)
			}
			rl := bld.Rules("foo")[0]
			env := CmdEnvironment{
				File: bld,
				Rule: rl,
				Args: tc.args,
			}
			bld, _ = cmdSetSelect(NewOpts(), env)
			got := strings.TrimSpace(string(build.Format(bld)))
			if got != tc.expected {
				t.Errorf("cmdSetSelect(%d):\ngot:\n%s\nexpected:\n%s", i, got, tc.expected)
			}
		})
	}
}

func TestExecuteCommandsOnInlineFile(t *testing.T) {
	tests := []struct {
		name        string
		fileContent []byte
		commands    []string
		wantOutput  []byte
	}{
		{
			name:        "creating_new_target_and_adding_deps",
			fileContent: nil,
			commands: []string{
				"new java_library foo|//package/path/BUILD",
				"add deps :bar|//package/path:foo",
			},
			wantOutput: []byte(strings.Join([]string{
				`java_library(`,
				`    name = "foo",`,
				`    deps = [":bar"],`,
				`)`,
				``}, "\n")),
		},
		{
			name: "adding_deps_to_existing_targets",
			fileContent: []byte(strings.Join([]string{
				`java_library(`,
				`    name = "foo",`,
				`)`,
				``,
				`java_library(`,
				`    name = "fruits",`,
				`    deps = ["//package/fruits:apples"],`,
				`)`,
				``}, "\n")),
			commands: []string{
				"add deps :bar|//package/path:foo",
				"add deps //package/fruits:oranges|//package/path:fruits",
			},
			wantOutput: []byte(strings.Join([]string{
				`java_library(`,
				`    name = "foo",`,
				`    deps = [":bar"],`,
				`)`,
				``,
				`java_library(`,
				`    name = "fruits",`,
				`    deps = [`,
				`        "//package/fruits:apples",`,
				`        "//package/fruits:oranges",`,
				`    ],`,
				`)`,
				``}, "\n")),
		},
		{
			name: "substituting_a_target",
			fileContent: []byte(strings.Join([]string{
				`java_library(`,
				`    name = "fruits",`,
				`    deps = ["//package/fruits:apples"],`,
				`)`,
				``}, "\n")),
			commands: []string{
				"replace deps //package/fruits:apples //package/fruits:oranges|//whatever/package/path:fruits",
			},
			wantOutput: []byte(strings.Join([]string{
				`java_library(`,
				`    name = "fruits",`,
				`    deps = ["//package/fruits:oranges"],`,
				`)`,
				``}, "\n")),
		},
		{
			name: "no_changes_does_not_return_any_diff",
			fileContent: []byte(strings.Join([]string{
				`java_library(`,
				`    name = "foo",`,
				`    deps = [":bar"],`,
				`)`,
				``}, "\n")),
			commands: []string{
				"add deps :bar |//whatever/package/path:foo",
			},
			wantOutput: []byte(strings.Join([]string{
				`java_library(`,
				`    name = "foo",`,
				`    deps = [":bar"],`,
				`)`,
				``}, "\n")),
		},
		{
			name: "unknown_file_type_formats_new_values",
			fileContent: []byte(strings.Join([]string{
				`foo(name = "bar")`,
				``}, "\n")),
			commands: []string{
				"set mode f(a=1,b=0755)|-:bar",
			},
			wantOutput: []byte(strings.Join([]string{
				`foo(`,
				`    name = "bar",`,
				`    mode = f(`,
				`        a = 1,`,
				`        b = 0o755,`,
				`    ),`,
				`)`,
				``}, "\n")),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			output, err := ExecuteCommandsOnInlineFile(tc.fileContent, tc.commands)
			if err != nil {
				t.Fatalf("Error, got error %v", err)
			}

			if diff := cmp.Diff(tc.wantOutput, output); diff != "" {
				t.Errorf("%s: (-want +got): %s", tc.name, diff)
			}
		})
	}
}

func TestTestExecuteCommandsOnInlineFileFailed(t *testing.T) {
	tests := []struct {
		name        string
		fileContent []byte
		commands    []string
		wantErr     error
	}{
		{
			name: "target_does_not_exist",
			commands: []string{
				"add deps :foo|//package/path:bar",
			},
			wantErr: fmt.Errorf("rule 'bar' not found"),
		},
		{
			name: "invalid_input",
			commands: []string{
				"completely invalid command",
			},
			wantErr: fmt.Errorf("rule 'completely invalid command' not found"),
		},
		{
			name: "missing_implementation",
			commands: []string{
				"extrapolate packages :foo|//package/path:bar",
			},
			wantErr: fmt.Errorf("invalid input commands, expected all commands to reference a single file"),
		},
		{
			name: "commands_for_multiple_files",
			commands: []string{
				"add deps :foo|//package/path:bar",
				"add deps :foo|//package2/path:bar",
			},
			wantErr: fmt.Errorf("invalid input commands, expected all commands to reference a single file"),
		},
		{
			name: "command_with_unexpected_target_semicolons",
			commands: []string{
				"add deps :foo|//package:path:bar",
			},
			wantErr: fmt.Errorf("invalid target name \"//package:path:bar\""),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			output, gotErr := ExecuteCommandsOnInlineFile(tc.fileContent, tc.commands)

			if output != nil {
				t.Fatalf("Error, got response for invalid input %v, expected error", output)
			}

			if diff := cmp.Diff(tc.wantErr.Error(), gotErr.Error()); diff != "" {
				t.Errorf("%s: (-want +got): %s", tc.name, diff)
			}
		})
	}
}

func TestGetIgnoredPrefixes(t *testing.T) {
	tmp, err := os.MkdirTemp("", "")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmp)

	tests := []struct {
		name          string
		bazelignore   string
		expected      []string
		expectError   bool
		errorContains string
	}{
		{
			name: "valid paths",
			bazelignore: `# Ignore these directories
ignored
a/ignored
b/c/d`,
			expected: []string{"ignored", "a/ignored", "b/c/d"},
		},
		{
			name:        "empty file",
			bazelignore: ` `,
			expected:    []string{},
		},
		{
			name: "only comments",
			bazelignore: `# This is a comment
# Another comment`,
			expected: []string{},
		},
		{
			name: "empty lines",
			bazelignore: `ignored

a/ignored

# comment
b/c/d`,
			expected: []string{"ignored", "a/ignored", "b/c/d"},
		},
		{
			name: "absolute paths",
			bazelignore: `/absolute/path
ignored
/another/absolute/path`,
			expected: []string{"ignored"},
		},
		{
			name:        "no file",
			bazelignore: "",
			expected:    []string{},
		},
		{
			name:        "trailing slash should be normalized",
			bazelignore: `ignored/`,
			expected:    []string{"ignored"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a new temporary directory for each test case
			testDir, err := os.MkdirTemp(tmp, "")
			if err != nil {
				t.Fatal(err)
			}

			if tt.bazelignore != "" {
				if err := os.WriteFile(filepath.Join(testDir, ".bazelignore"), []byte(tt.bazelignore), 0644); err != nil {
					t.Fatal(err)
				}
			}

			got := getIgnoredPrefixes(testDir)
			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("getIgnoredPrefixes() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestShouldIgnorePath(t *testing.T) {
	tmp, err := os.MkdirTemp("", "")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmp)

	tests := []struct {
		name            string
		path            string
		ignoredPrefixes []string
		want            bool
	}{
		{
			name:            "exact match",
			path:            filepath.Join(tmp, "foo"),
			ignoredPrefixes: []string{"foo"},
			want:            true,
		},
		{
			name:            "subdirectory",
			path:            filepath.Join(tmp, "foo", "bar"),
			ignoredPrefixes: []string{"foo"},
			want:            true,
		},
		{
			name:            "similar prefix but not directory",
			path:            filepath.Join(tmp, "foobar"),
			ignoredPrefixes: []string{"foo"},
			want:            false, // Should not ignore "foobar" when only "foo" is ignored
		},
		{
			name:            "matched with multiple prefixes",
			path:            filepath.Join(tmp, "foobar"),
			ignoredPrefixes: []string{"foo2", "foobar", "baz"},
			want:            true,
		},
		{
			name:            "no match",
			path:            filepath.Join(tmp, "bar"),
			ignoredPrefixes: []string{"foo", "baz"},
			want:            false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := shouldIgnorePath(tt.path, tmp, tt.ignoredPrefixes)
			if got != tt.want {
				t.Errorf("shouldIgnorePath(%q, %q, %v) = %v, want %v",
					tt.path, tmp, tt.ignoredPrefixes, got, tt.want)
			}
		})
	}
}

func TestSplitOnNonEscaped(t *testing.T) {
	tests := []struct {
		name  string
		input string
		sep   byte
		lim   int
		want  []string
	}{
		{
			name:  "no_split",
			input: "one:two",
			sep:   '|',
			lim:   -1,
			want:  []string{"one:two"},
		},
		{
			name:  "split_to_two",
			input: "one:two",
			sep:   ':',
			lim:   2,
			want:  []string{"one", "two"},
		},
		{
			name:  "split_with_limit",
			input: "one:two:three:four",
			sep:   ':',
			lim:   2,
			want:  []string{"one", "two:three:four"},
		},
		{
			name:  "split_without_limit",
			input: "one:two:three:four",
			sep:   ':',
			lim:   -1,
			want:  []string{"one", "two", "three", "four"},
		},
		{
			name:  "does_not_split_on_escaped",
			input: `one\:two:three`,
			sep:   ':',
			lim:   2,
			want:  []string{`one\:two`, "three"},
		},
		{
			name:  "split_on_pipe",
			input: `one|two|three`,
			sep:   '|',
			lim:   -1,
			want:  []string{"one", "two", "three"},
		},
		{
			name:  "skip_escaped_pipes",
			input: `one\|two|three`,
			sep:   '|',
			lim:   -1,
			want:  []string{`one\|two`, "three"},
		},
		{
			name:  "split_with_unicode",
			input: `😉|❤️|😁`,
			sep:   '|',
			lim:   -1,
			want:  []string{"😉", "❤️", "😁"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := splitOnNonEscaped(tc.input, tc.sep, tc.lim)
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Fatalf("splitOnNonEscaped returned diff -want +got %v", diff)
			}
		})
	}
}

func TestBuildozerDisableSymlinkSafety(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Symlink safety checks are only supported on Linux")
	}
	wsDir := t.TempDir()
	outsideDir := t.TempDir()

	if err := os.WriteFile(filepath.Join(wsDir, "WORKSPACE"), nil, 0755); err != nil {
		t.Fatal(err)
	}

	outsideBuildFile := filepath.Join(outsideDir, "BUILD")
	initialContent := `cc_library(
    name = "lib",
)
`
	if err := os.WriteFile(outsideBuildFile, []byte(initialContent), 0644); err != nil {
		t.Fatal(err)
	}

	symlinkBuildFile := filepath.Join(wsDir, "BUILD")
	if err := os.Symlink(outsideBuildFile, symlinkBuildFile); err != nil {
		t.Fatal(err)
	}

	// 1. With DisableSymlinkSafety = false, Buildozer editing the file should fail (return 1 or error)
	opts := NewOpts()
	opts.RootDir = wsDir
	opts.DisableSymlinkSafety = false
	exitCode := Buildozer(opts, []string{"add deps //foo:bar", "//:lib"})
	if exitCode == 0 {
		t.Errorf("Buildozer with DisableSymlinkSafety=false succeeded on symlink pointing outside workspace, want error (non-zero exit code)")
	}

	// 2. With DisableSymlinkSafety = true, Buildozer should succeed and edit outsideBuildFile
	opts = NewOpts()
	opts.RootDir = wsDir
	opts.DisableSymlinkSafety = true
	exitCode = Buildozer(opts, []string{"add deps //foo:bar", "//:lib"})
	if exitCode != 0 {
		t.Fatalf("Buildozer with DisableSymlinkSafety=true failed with exit code %d", exitCode)
	}

	content, err := os.ReadFile(outsideBuildFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), "//foo:bar") {
		t.Errorf("outside BUILD file did not contain added dependency, content:\n%s", string(content))
	}
}

func TestBuildozerWithTypeAliases(t *testing.T) {
	buildFile := `type Numeric = int | float
type OptionalDict[T, U] = dict[T, U] | None
_: Any # Enable type checking

foo(
    name = "foo",
    deps = ["//a"],
)
`
	bld, err := build.Parse("test.bzl", []byte(buildFile))
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	rl := bld.Rules("foo")[0]
	env := CmdEnvironment{
		File: bld,
		Rule: rl,
		Args: []string{"deps", "//b"},
	}
	bld, _ = cmdAdd(NewOpts(), env)
	got := string(build.Format(bld))
	expected := `type Numeric = int | float
type OptionalDict[T, U] = dict[T, U] | None
_: Any  # Enable type checking

foo(
    name = "foo",
    deps = ["//a", "//b"],
)
`
	if got != expected {
		t.Errorf("got %q, want %q", got, expected)
	}
}

func TestAllListsStrings(t *testing.T) {
	tests := []struct {
		name      string
		buildFile string
		want      []string
	}{
		{
			name:      "single_list",
			buildFile: `foo(name = "foo", deps = [":a", ":b"])`,
			want:      []string{":a", ":b"},
		},
		{
			name:      "empty_list",
			buildFile: `foo(name = "foo", deps = [])`,
			want:      []string{},
		},
		{
			name:      "empty_list_plus_select",
			buildFile: `foo(name = "foo", deps = [] + select({"//cond": [":a"]}))`,
			want:      []string{},
		},
		{
			name:      "concatenated_lists",
			buildFile: `foo(name = "foo", deps = [":a"] + [":b", ":c"])`,
			want:      []string{":a", ":b", ":c"},
		},
		{
			name:      "list_plus_select",
			buildFile: `foo(name = "foo", deps = [":a", ":b"] + select({"//cond": [":c"]}))`,
			want:      []string{":a", ":b"},
		},
		{
			name:      "var_plus_list_plus_select_plus_list",
			buildFile: `foo(name = "foo", deps = VAR + [":a"] + select({"//cond": [":c"]}) + [":b"])`,
			want:      []string{":a", ":b"},
		},
		{
			name:      "var_only",
			buildFile: `foo(name = "foo", deps = VAR)`,
			want:      nil,
		},
		{
			name:      "select_only",
			buildFile: `foo(name = "foo", deps = select({"//cond": [":c"]}))`,
			want:      nil,
		},
		{
			name:      "missing_attr",
			buildFile: `foo(name = "foo")`,
			want:      nil,
		},
		{
			name:      "non_string_element_in_list",
			buildFile: `foo(name = "foo", deps = [":a" % 1] + [":b"])`,
			want:      nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bld, err := build.Parse("BUILD", []byte(tc.buildFile))
			if err != nil {
				t.Fatalf("build.Parse(\"BUILD\", %q) failed: %v", tc.buildFile, err)
			}
			rl := bld.Rules("foo")[0]
			got := AllListsStrings(rl.Attr("deps"))
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("AllListsStrings(%q) returned unexpected diff (-want +got):\n%s", tc.buildFile, diff)
			}
		})
	}
}

func TestCmdPrintAllLists(t *testing.T) {
	wsDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(wsDir, "WORKSPACE"), nil, 0644); err != nil {
		t.Fatalf("os.WriteFile() failed: %v", err)
	}
	buildFile := `foo(
    name = "foo",
    deps = VAR + [":a", ":b"] + select({"//cond": [":c"]}) + [":d"],
    visibility = VIS_VAR + ["//foo:__pkg__"],
    tags = ONLY_VAR,
    copts = select({"//cond": ["-DFOO"]}),
)
`
	if err := os.WriteFile(filepath.Join(wsDir, "BUILD"), []byte(buildFile), 0644); err != nil {
		t.Fatalf("os.WriteFile() failed: %v", err)
	}

	tests := []struct {
		name    string
		args    []string
		wantOut string
		wantErr string
	}{
		{
			name:    "print_all_lists_command",
			args:    []string{"print_all_lists name deps visibility tags copts", "//:foo"},
			wantOut: "foo [:a :b :d] [//foo:__pkg__] ONLY_VAR select({\"//cond\": [\"-DFOO\"]})\n",
		},
		{
			name:    "missing_attr",
			args:    []string{"print_all_lists missing", "//:foo"},
			wantOut: "(missing)\n",
			wantErr: "rule \"//:foo\" has no attribute \"missing\"\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var out, errOut strings.Builder
			opts := NewOpts()
			opts.RootDir = wsDir
			opts.OutWriter = &out
			opts.ErrWriter = &errOut

			if exitCode := Buildozer(opts, tc.args); exitCode != 0 {
				t.Fatalf("Buildozer(opts, %q) = %d, want 0", tc.args, exitCode)
			}
			if got := out.String(); got != tc.wantOut {
				t.Errorf("Buildozer(opts, %q) stdout = %q, want %q", tc.args, got, tc.wantOut)
			}
			if got := errOut.String(); got != tc.wantErr {
				t.Errorf("Buildozer(opts, %q) stderr = %q, want %q", tc.args, got, tc.wantErr)
			}
		})
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}

func TestParseCommandsValidation(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
	}{
		{name: "too_few_args", args: []string{"add deps", "//:a"}},
		{name: "too_many_args", args: []string{"rename a b extra", "//:a"}},
		{name: "set_kind_without_value", args: []string{"set kind", "//:a"}},
		{name: "set_raw_expr_without_value", args: []string{"set srcs:expr", "//:a"}},
		{name: "set_if_absent_raw_expr_without_value", args: []string{"set_if_absent srcs:expr", "//:a"}},
		{name: "use_repo_add_without_name", args: []string{"use_repo_add dev @repo//ext.bzl", "//MODULE.bazel:all"}},
		{name: "use_repo_remove_without_name", args: []string{"use_repo_remove dev @repo//ext.bzl", "//MODULE.bazel:all"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var ue usageError
			if _, _, err := parseCommands(tc.args); !errors.As(err, &ue) {
				t.Errorf("parseCommands(%q) err = %v, want usageError", tc.args, err)
			}
		})
	}

	wsDir := filepath.Join(t.TempDir(), "ws")
	if err := os.MkdirAll(wsDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wsDir, "WORKSPACE"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wsDir, "BUILD"), []byte("foo(\n    name = \"a\",\n    deps = [\":x\"],\n)\n"), 0644); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "set_unknown_attr_type", args: []string{"set deps:foo bar", "//:a"}, wantErr: `unknown attr type: "foo"`},
		{name: "set_if_absent_unknown_attr_type", args: []string{"set_if_absent deps:foo bar", "//:a"}, wantErr: `unknown attr type: "foo"`},
		{name: "set_if_absent_kind", args: []string{"set_if_absent kind", "//:a"}, wantErr: "setting 'kind' is not allowed for set_if_absent"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := parseCommands(tc.args); err != nil {
				t.Fatalf("parseCommands(%q) unexpected error: %v", tc.args, err)
			}
			var out, errOut strings.Builder
			opts := NewOpts()
			opts.RootDir = wsDir
			opts.OutWriter = &out
			opts.ErrWriter = &errOut
			if got := Buildozer(opts, tc.args); got != 2 {
				t.Errorf("Buildozer(%q) = %d, want 2; stderr: %s", tc.args, got, errOut.String())
			}
			if !strings.Contains(errOut.String(), tc.wantErr) {
				t.Errorf("stderr = %q, want substring %q", errOut.String(), tc.wantErr)
			}
		})
	}
	for _, tc := range []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "too_few_args", args: []string{"add deps", "//:a"}, wantErr: "Too few arguments for command 'add'"},
		{name: "set_kind_without_value", args: []string{"set kind", "//:a"}, wantErr: `missing value for attribute "kind"`},
		{name: "set_raw_expr_without_value", args: []string{"set srcs:expr", "//:a"}, wantErr: `missing value for attribute "srcs"`},
		{name: "use_repo_add_without_name", args: []string{"use_repo_add dev @repo//ext.bzl", "//MODULE.bazel:all"}, wantErr: "use_repo_add: missing extension name"},
	} {
		t.Run("buildozer_"+tc.name, func(t *testing.T) {
			var out, errOut strings.Builder
			opts := NewOpts()
			opts.RootDir = wsDir
			opts.OutWriter = &out
			opts.ErrWriter = &errOut
			if got := Buildozer(opts, tc.args); got != 1 {
				t.Errorf("Buildozer(%q) = %d, want 1; stderr: %s", tc.args, got, errOut.String())
			}
			if !strings.Contains(errOut.String(), tc.wantErr) {
				t.Errorf("stderr = %q, want substring %q", errOut.String(), tc.wantErr)
			}
		})
	}
}

func TestBuildozerMarshalErrors(t *testing.T) {
	wsDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(wsDir, "WORKSPACE"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wsDir, "BUILD"), []byte("foo(name = \"bad\", desc = \"\\377\")\n"), 0644); err != nil {
		t.Fatal(err)
	}

	t.Run("proto_invalid_utf8", func(t *testing.T) {
		var out, errOut strings.Builder
		opts := NewOpts()
		opts.RootDir = wsDir
		opts.IsPrintingProto = true
		opts.OutWriter = &out
		opts.ErrWriter = &errOut
		if got := Buildozer(opts, []string{"print desc", "//:bad"}); got != 2 {
			t.Errorf("Buildozer() = %d, want 2; stderr: %s", got, errOut.String())
		}
		if out.Len() != 0 {
			t.Errorf("stdout = %q, want empty", out.String())
		}
		if !strings.Contains(errOut.String(), "marshaling error:") {
			t.Errorf("stderr = %q, want substring %q", errOut.String(), "marshaling error:")
		}
	})

	t.Run("json_write_error", func(t *testing.T) {
		var errOut strings.Builder
		opts := NewOpts()
		opts.RootDir = wsDir
		opts.IsPrintingJSON = true
		opts.OutWriter = failingWriter{}
		opts.ErrWriter = &errOut
		if got := Buildozer(opts, []string{"print name", "//:bad"}); got != 2 {
			t.Errorf("Buildozer() = %d, want 2; stderr: %s", got, errOut.String())
		}
		if !strings.Contains(errOut.String(), "json marshaling error:") {
			t.Errorf("stderr = %q, want substring %q", errOut.String(), "json marshaling error:")
		}
	})
}

func TestTargetExpressionToBuildFilesUnresolvedCWD(t *testing.T) {
	switch runtime.GOOS {
	case "windows":
		t.Skip("cannot remove current working directory on Windows")
	case "darwin":
		// macOS libc getcwd resolves via F_GETPATH / vnode cache, so os.Getwd
		// continues to succeed after the current directory has been unlinked.
		t.Skip("os.Getwd still resolves an unlinked current working directory on macOS")
	}
	dead := filepath.Join(t.TempDir(), "gone")
	if err := os.Mkdir(dead, 0755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dead)
	if err := os.Remove(dead); err != nil {
		t.Fatal(err)
	}
	if _, err := targetExpressionToBuildFiles("", ":a", false); err == nil || !strings.Contains(err.Error(), "cannot make path absolute") {
		t.Errorf("targetExpressionToBuildFiles() err = %v, want error containing %q", err, "cannot make path absolute")
	}
}

func TestBuildozerBatch(t *testing.T) {
	setupWorkspace := func(t *testing.T, files map[string]string) string {
		t.Helper()
		wsDir := t.TempDir()
		if err := os.WriteFile(filepath.Join(wsDir, "WORKSPACE"), nil, 0644); err != nil {
			t.Fatalf("os.WriteFile(WORKSPACE) failed: %v", err)
		}
		for relPath, content := range files {
			fullPath := filepath.Join(wsDir, relPath)
			if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
				t.Fatalf("os.MkdirAll(%q) failed: %v", filepath.Dir(fullPath), err)
			}
			if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
				t.Fatalf("os.WriteFile(%q) failed: %v", relPath, err)
			}
		}
		return wsDir
	}

	t.Run("multiple_commands_and_targets", func(t *testing.T) {
		wsDir := setupWorkspace(t, map[string]string{
			"BUILD":     "foo(name = \"a\", deps = [\":x\"])\n",
			"sub/BUILD": "foo(name = \"b\", deps = [\":y\"])\n",
		})
		var out, errOut strings.Builder
		opts := NewOpts()
		opts.RootDir = wsDir
		opts.OutWriter = &out
		opts.ErrWriter = &errOut

		batch := []BuildozerCommand{
			{
				Commands: []Command{{Command: "add", Args: []string{"deps", "//common:lib"}}},
				Targets:  []string{"//:a", "//sub:b"},
			},
			{
				Commands: []Command{{Command: "set", Args: []string{"deprecation", "a | b\nc"}}},
				Targets:  []string{"//:a"},
			},
		}
		if got := BuildozerBatch(opts, batch); got != 0 {
			t.Fatalf("BuildozerBatch() = %d, want 0; stderr: %s", got, errOut.String())
		}

		gotRoot, err := os.ReadFile(filepath.Join(wsDir, "BUILD"))
		if err != nil {
			t.Fatalf("os.ReadFile(BUILD) failed: %v", err)
		}
		wantRoot := "foo(\n    name = \"a\",\n    deprecation = \"a | b\\nc\",\n    deps = [\n        \":x\",\n        \"//common:lib\",\n    ],\n)\n"
		if diff := cmp.Diff(wantRoot, string(gotRoot)); diff != "" {
			t.Errorf("BUILD diff (-want +got):\n%s", diff)
		}

		gotSub, err := os.ReadFile(filepath.Join(wsDir, "sub/BUILD"))
		if err != nil {
			t.Fatalf("os.ReadFile(sub/BUILD) failed: %v", err)
		}
		wantSub := "foo(\n    name = \"b\",\n    deps = [\n        \":y\",\n        \"//common:lib\",\n    ],\n)\n"
		if diff := cmp.Diff(wantSub, string(gotSub)); diff != "" {
			t.Errorf("sub/BUILD diff (-want +got):\n%s", diff)
		}
	})

	t.Run("rename_and_modify_same_target", func(t *testing.T) {
		wsDir := setupWorkspace(t, map[string]string{
			"BUILD": "foo(\n    name = \"a\",\n    deps = [\":x\"],\n)\n",
		})
		var out, errOut strings.Builder
		opts := NewOpts()
		opts.RootDir = wsDir
		opts.OutWriter = &out
		opts.ErrWriter = &errOut

		batch, err := ParseBuildozerCommands(opts, []string{"set name renamed", "add deps :y", "//:a"})
		if err != nil {
			t.Fatalf("ParseBuildozerCommands() error: %v", err)
		}
		if got := BuildozerBatch(opts, batch); got != 0 {
			t.Fatalf("BuildozerBatch() = %d, want 0; stderr: %s", got, errOut.String())
		}
		gotRoot, err := os.ReadFile(filepath.Join(wsDir, "BUILD"))
		if err != nil {
			t.Fatalf("os.ReadFile(BUILD) failed: %v", err)
		}
		wantRoot := "foo(\n    name = \"renamed\",\n    deps = [\n        \":x\",\n        \":y\",\n    ],\n)\n"
		if diff := cmp.Diff(wantRoot, string(gotRoot)); diff != "" {
			t.Errorf("BUILD diff (-want +got):\n%s", diff)
		}
	})

	t.Run("no_changes_returns_3", func(t *testing.T) {
		wsDir := setupWorkspace(t, map[string]string{
			"BUILD": "foo(\n    name = \"a\",\n    deps = [\":x\"],\n)\n",
		})
		var out, errOut strings.Builder
		opts := NewOpts()
		opts.RootDir = wsDir
		opts.OutWriter = &out
		opts.ErrWriter = &errOut

		batch := []BuildozerCommand{
			{
				Commands: []Command{{Command: "add", Args: []string{"deps", ":x"}}},
				Targets:  []string{"//:a"},
			},
		}
		if got := BuildozerBatch(opts, batch); got != 3 {
			t.Fatalf("BuildozerBatch() = %d, want 3; stderr: %s", got, errOut.String())
		}
	})

	t.Run("malformed_args_rejected_during_validation", func(t *testing.T) {
		tests := []struct {
			name    string
			files   map[string]string
			target  string
			cmd     Command
			wantErr string
		}{
			{
				name:    "set_kind_without_value",
				files:   map[string]string{"BUILD": "foo(name = \"a\")\n"},
				target:  "//:a",
				cmd:     Command{Command: "set", Args: []string{"kind"}},
				wantErr: `missing value for attribute "kind"`,
			},
			{
				name:    "set_raw_expr_without_value",
				files:   map[string]string{"BUILD": "foo(name = \"a\")\n"},
				target:  "//:a",
				cmd:     Command{Command: "set", Args: []string{"srcs:expr"}},
				wantErr: `missing value for attribute "srcs"`,
			},
			{
				name:    "set_if_absent_raw_expr_without_value",
				files:   map[string]string{"BUILD": "foo(name = \"a\")\n"},
				target:  "//:a",
				cmd:     Command{Command: "set_if_absent", Args: []string{"srcs:expr"}},
				wantErr: `missing value for attribute "srcs"`,
			},
			{
				name: "use_repo_add_dev_extension_without_name",
				files: map[string]string{
					"MODULE.bazel": "module(name = \"m\")\n",
				},
				target:  "//MODULE.bazel:all",
				cmd:     Command{Command: "use_repo_add", Args: []string{"dev", "@repo//ext.bzl"}},
				wantErr: `use_repo_add: missing extension name after "@repo//ext.bzl"`,
			},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				wsDir := setupWorkspace(t, tc.files)
				var out, errOut strings.Builder
				opts := NewOpts()
				opts.RootDir = wsDir
				opts.OutWriter = &out
				opts.ErrWriter = &errOut
				batch := []BuildozerCommand{{Commands: []Command{tc.cmd}, Targets: []string{tc.target}}}
				if got := BuildozerBatch(opts, batch); got != 1 {
					t.Errorf("BuildozerBatch() = %d, want 1 (usage error); stderr: %s", got, errOut.String())
				}
				if !strings.Contains(errOut.String(), tc.wantErr) {
					t.Errorf("stderr = %q, want substring %q", errOut.String(), tc.wantErr)
				}
			})
		}
	})

	t.Run("errors", func(t *testing.T) {
		tests := []struct {
			name    string
			setup   func(*Options)
			batch   []BuildozerCommand
			wantErr string
		}{
			{
				name: "commands_files_set",
				setup: func(o *Options) {
					o.CommandsFiles = []string{"cmds.txt"}
				},
				batch:   []BuildozerCommand{{Commands: []Command{{Command: "add", Args: []string{"deps", ":x"}}}, Targets: []string{"//:a"}}},
				wantErr: "error: CommandsFiles cannot be set with BuildozerBatch\n",
			},
			{
				name: "invalid_num_io",
				setup: func(o *Options) {
					o.NumIO = 0
				},
				batch:   []BuildozerCommand{{Commands: []Command{{Command: "add", Args: []string{"deps", ":x"}}}, Targets: []string{"//:a"}}},
				wantErr: "NumIO must be at least 1; got 0 (are you using `NewOpts`?)\n",
			},
			{
				name:    "no_commands",
				batch:   []BuildozerCommand{{Targets: []string{"//:a"}}},
				wantErr: "error: entry must specify at least one command\n",
			},
			{
				name:    "no_targets",
				batch:   []BuildozerCommand{{Commands: []Command{{Command: "add", Args: []string{"deps", ":x"}}}}},
				wantErr: "error: command must specify at least one target\n",
			},
			{
				name:    "blank_target",
				batch:   []BuildozerCommand{{Commands: []Command{{Command: "add", Args: []string{"deps", ":x"}}}, Targets: []string{"//:a", "   "}}},
				wantErr: "error: empty target label\n",
			},
			{
				name:    "unknown_command",
				batch:   []BuildozerCommand{{Commands: []Command{{Command: "nonexistent_cmd", Args: []string{}}}, Targets: []string{"//:a"}}},
				wantErr: "error: unknown command \"nonexistent_cmd\"\n",
			},
			{
				name:    "too_few_arguments",
				batch:   []BuildozerCommand{{Commands: []Command{{Command: "add", Args: []string{"deps"}}}, Targets: []string{"//:a"}}},
				wantErr: "error: Too few arguments for command 'add', expected at least 2.\n",
			},
			{
				name:    "too_many_arguments",
				batch:   []BuildozerCommand{{Commands: []Command{{Command: "delete", Args: []string{"extra"}}}, Targets: []string{"//:a"}}},
				wantErr: "error: Too many arguments for command 'delete', expected at most 0.\n",
			},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				var out, errOut strings.Builder
				opts := NewOpts()
				opts.OutWriter = &out
				opts.ErrWriter = &errOut
				if tc.setup != nil {
					tc.setup(opts)
				}
				if got := BuildozerBatch(opts, tc.batch); got != 1 {
					t.Errorf("BuildozerBatch() = %d, want 1", got)
				}
				if got := errOut.String(); got != tc.wantErr {
					t.Errorf("stderr = %q, want %q", got, tc.wantErr)
				}
			})
		}
	})

	t.Run("execution_time_attr_errors_and_keep_going", func(t *testing.T) {
		for _, tc := range []struct {
			name    string
			args    []string
			cmd     Command
			wantErr string
		}{
			{
				name:    "set_unknown_attr_type",
				args:    []string{"set deps:foo bar", "//:a"},
				cmd:     Command{Command: "set", Args: []string{"deps:foo", "bar"}},
				wantErr: `unknown attr type: "foo"`,
			},
			{
				name:    "set_if_absent_unknown_attr_type",
				args:    []string{"set_if_absent deps:foo bar", "//:a"},
				cmd:     Command{Command: "set_if_absent", Args: []string{"deps:foo", "bar"}},
				wantErr: `unknown attr type: "foo"`,
			},
			{
				name:    "set_if_absent_kind",
				args:    []string{"set_if_absent kind", "//:a"},
				cmd:     Command{Command: "set_if_absent", Args: []string{"kind"}},
				wantErr: "setting 'kind' is not allowed for set_if_absent",
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := ParseBuildozerCommands(NewOpts(), tc.args); err != nil {
					t.Fatalf("ParseBuildozerCommands(%q) unexpected error: %v", tc.args, err)
				}
				wsDir := setupWorkspace(t, map[string]string{
					"BUILD": "foo(\n    name = \"a\",\n    deps = [\":x\"],\n)\n",
				})
				var out, errOut strings.Builder
				opts := NewOpts()
				opts.RootDir = wsDir
				opts.KeepGoing = true
				opts.OutWriter = &out
				opts.ErrWriter = &errOut
				batch := []BuildozerCommand{
					{Commands: []Command{tc.cmd, {Command: "add", Args: []string{"deps", ":y"}}}, Targets: []string{"//:a"}},
				}
				if got := BuildozerBatch(opts, batch); got != 2 {
					t.Errorf("BuildozerBatch() = %d, want 2; stderr: %s", got, errOut.String())
				}
				if !strings.Contains(errOut.String(), tc.wantErr) {
					t.Errorf("stderr = %q, want substring %q", errOut.String(), tc.wantErr)
				}
				got, err := os.ReadFile(filepath.Join(wsDir, "BUILD"))
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(string(got), `":y"`) {
					t.Errorf("KeepGoing did not apply subsequent command:\n%s", string(got))
				}

				errOut.Reset()
				if got := Buildozer(opts, tc.args); got != 2 {
					t.Errorf("Buildozer(%q) = %d, want 2; stderr: %s", tc.args, got, errOut.String())
				}
				if !strings.Contains(errOut.String(), tc.wantErr) {
					t.Errorf("Buildozer stderr = %q, want substring %q", errOut.String(), tc.wantErr)
				}
			})
		}
	})

	t.Run("later_entry_validation_error_leaves_earlier_targets_untouched", func(t *testing.T) {
		initial := "foo(\n    name = \"a\",\n    deps = [\":x\"],\n)\n"
		wsDir := setupWorkspace(t, map[string]string{
			"BUILD": initial,
		})
		var out, errOut strings.Builder
		opts := NewOpts()
		opts.RootDir = wsDir
		opts.OutWriter = &out
		opts.ErrWriter = &errOut

		batch := []BuildozerCommand{
			{
				Commands: []Command{{Command: "add", Args: []string{"deps", "//common:lib"}}},
				Targets:  []string{"//:a"},
			},
			{
				Commands: []Command{{Command: "nonexistent_cmd"}},
				Targets:  []string{"//:a"},
			},
		}
		if got := BuildozerBatch(opts, batch); got != 1 {
			t.Fatalf("BuildozerBatch() = %d, want 1; stderr: %s", got, errOut.String())
		}
		got, err := os.ReadFile(filepath.Join(wsDir, "BUILD"))
		if err != nil {
			t.Fatalf("os.ReadFile(BUILD) failed: %v", err)
		}
		if string(got) != initial {
			t.Errorf("BUILD was modified:\n%s", string(got))
		}
	})

	t.Run("nil_writers_defaulted", func(t *testing.T) {
		if got := BuildozerBatch(&Options{NumIO: 1}, []BuildozerCommand{{}}); got != 1 {
			t.Errorf("BuildozerBatch() = %d, want 1", got)
		}
	})

	t.Run("concurrent_multi_file_new_load_and_dict_remove", func(t *testing.T) {
		wsDir := setupWorkspace(t, map[string]string{
			"p1/BUILD": "foo(\n    name = \"r1\",\n    attrs = {\"a:b\": \"1\", \"keep\": \"2\"},\n)\n",
			"p2/BUILD": "foo(\n    name = \"r2\",\n    attrs = {\"a:b\": \"1\", \"keep\": \"2\"},\n)\n",
			"p3/BUILD": "foo(\n    name = \"r3\",\n    attrs = {\"a:b\": \"1\", \"keep\": \"2\"},\n)\n",
			"p4/BUILD": "foo(\n    name = \"r4\",\n    attrs = {\"a:b\": \"1\", \"keep\": \"2\"},\n)\n",
		})
		var out, errOut strings.Builder
		opts := NewOpts()
		opts.RootDir = wsDir
		opts.NumIO = 4
		opts.OutWriter = &out
		opts.ErrWriter = &errOut

		batch := []BuildozerCommand{
			{
				Commands: []Command{{Command: "new_load", Args: []string{"//tools:defs.bzl", "my_alias=foo"}}},
				Targets:  []string{"//...:__pkg__"},
			},
			{
				Commands: []Command{{Command: "dict_remove", Args: []string{"attrs", `a\:b`}}},
				Targets:  []string{"//...:all"},
			},
		}
		if got := BuildozerBatch(opts, batch); got != 0 {
			t.Fatalf("BuildozerBatch() = %d, want 0; stderr: %s", got, errOut.String())
		}
		for _, pkg := range []string{"p1", "p2", "p3", "p4"} {
			got, err := os.ReadFile(filepath.Join(wsDir, pkg, "BUILD"))
			if err != nil {
				t.Fatal(err)
			}
			content := string(got)
			if !strings.Contains(content, `load("//tools:defs.bzl", my_alias = "foo")`) {
				t.Errorf("%s/BUILD missing expected aliased load:\n%s", pkg, content)
			}
			if strings.Contains(content, `"a:b"`) || !strings.Contains(content, `"keep"`) {
				t.Errorf("%s/BUILD dict_remove result unexpected:\n%s", pkg, content)
			}
		}
	})

	t.Run("invalid_utf8_proto_marshal_error", func(t *testing.T) {
		wsDir := setupWorkspace(t, map[string]string{
			"BUILD": "foo(name = \"bad\", desc = \"\\377\")\n",
		})
		var out, errOut strings.Builder
		opts := NewOpts()
		opts.RootDir = wsDir
		opts.IsPrintingProto = true
		opts.OutWriter = &out
		opts.ErrWriter = &errOut

		batch := []BuildozerCommand{
			{Commands: []Command{{Command: "print", Args: []string{"desc"}}}, Targets: []string{"//:bad"}},
		}
		if got := BuildozerBatch(opts, batch); got != 2 {
			t.Errorf("BuildozerBatch() = %d, want 2; stderr: %s", got, errOut.String())
		}
		if out.Len() != 0 {
			t.Errorf("stdout = %q, want empty", out.String())
		}
		if !strings.Contains(errOut.String(), "marshaling error:") {
			t.Errorf("stderr = %q, want substring %q", errOut.String(), "marshaling error:")
		}
	})

	t.Run("json_marshal_write_error", func(t *testing.T) {
		wsDir := setupWorkspace(t, map[string]string{
			"BUILD": "foo(name = \"a\")\n",
		})
		var errOut strings.Builder
		opts := NewOpts()
		opts.RootDir = wsDir
		opts.IsPrintingJSON = true
		opts.OutWriter = failingWriter{}
		opts.ErrWriter = &errOut

		batch := []BuildozerCommand{
			{Commands: []Command{{Command: "print", Args: []string{"name"}}}, Targets: []string{"//:a"}},
		}
		if got := BuildozerBatch(opts, batch); got != 2 {
			t.Errorf("BuildozerBatch() = %d, want 2; stderr: %s", got, errOut.String())
		}
		if !strings.Contains(errOut.String(), "json marshaling error:") {
			t.Errorf("stderr = %q, want substring %q", errOut.String(), "json marshaling error:")
		}
	})

	t.Run("nil_opts", func(t *testing.T) {
		if got := BuildozerBatch(nil, nil); got != 0 {
			t.Errorf("BuildozerBatch(nil, nil) = %d, want 0", got)
		}
		if got := BuildozerBatch(nil, []BuildozerCommand{{Targets: []string{"//:a"}}}); got != 1 {
			t.Errorf("BuildozerBatch(nil, invalid) = %d, want 1", got)
		}
	})

	t.Run("unresolved_cwd_returns_error", func(t *testing.T) {
		switch runtime.GOOS {
		case "windows":
			t.Skip("cannot remove current working directory on Windows")
		case "darwin":
			// macOS libc getcwd resolves via F_GETPATH / vnode cache, so os.Getwd
			// continues to succeed after the current directory has been unlinked.
			t.Skip("os.Getwd still resolves an unlinked current working directory on macOS")
		}
		dead := filepath.Join(t.TempDir(), "gone")
		if err := os.Mkdir(dead, 0755); err != nil {
			t.Fatal(err)
		}
		t.Chdir(dead)
		if err := os.Remove(dead); err != nil {
			t.Fatal(err)
		}
		var out, errOut strings.Builder
		opts := NewOpts()
		opts.OutWriter = &out
		opts.ErrWriter = &errOut

		batch := []BuildozerCommand{
			{Commands: []Command{{Command: "print", Args: []string{"name"}}}, Targets: []string{":a"}},
		}
		if got := BuildozerBatch(opts, batch); got != 2 {
			t.Errorf("BuildozerBatch() = %d, want 2; stderr: %s", got, errOut.String())
		}
		if !strings.Contains(errOut.String(), "cannot make path absolute") {
			t.Errorf("stderr = %q, want substring %q", errOut.String(), "cannot make path absolute")
		}
	})

	t.Run("disable_symlink_safety_rejected", func(t *testing.T) {
		dir := setupWorkspace(t, map[string]string{
			"BUILD": `cc_library(name = "a")` + "\n",
		})
		var errOut strings.Builder
		opts := NewOpts()
		opts.RootDir = dir
		opts.DisableSymlinkSafety = true
		opts.ErrWriter = &errOut

		batch := []BuildozerCommand{
			{Commands: []Command{{Command: "add", Args: []string{"tags", "t"}}}, Targets: []string{"//:a"}},
		}
		if got := BuildozerBatch(opts, batch); got != 1 {
			t.Errorf("BuildozerBatch(DisableSymlinkSafety=true) = %d, want 1", got)
		}
		if !strings.Contains(errOut.String(), "DisableSymlinkSafety") {
			t.Errorf("stderr = %q, want DisableSymlinkSafety rejection", errOut.String())
		}
	})

	t.Run("ignores_global_disable_symlink_safety", func(t *testing.T) {
		if runtime.GOOS != "linux" {
			t.Skip("Symlink safety checks are only supported on Linux")
		}
		helperWs := setupWorkspace(t, map[string]string{
			"BUILD": `cc_library(name = "ok")` + "\n",
		})
		t.Cleanup(func() {
			var out, errOut strings.Builder
			resetOpts := NewOpts()
			resetOpts.RootDir = helperWs
			resetOpts.OutWriter = &out
			resetOpts.ErrWriter = &errOut
			Buildozer(resetOpts, []string{"print name", "//:ok"})
		})

		// Simulate an earlier Buildozer call leaving file.DisableSymlinkSafety enabled.
		var out, errOut strings.Builder
		disableOpts := NewOpts()
		disableOpts.RootDir = helperWs
		disableOpts.DisableSymlinkSafety = true
		disableOpts.OutWriter = &out
		disableOpts.ErrWriter = &errOut
		if got := Buildozer(disableOpts, []string{"print name", "//:ok"}); got != 0 {
			t.Fatalf("Buildozer(DisableSymlinkSafety=true) = %d, want 0; stderr: %s", got, errOut.String())
		}

		wsDir := t.TempDir()
		outsideDir := t.TempDir()
		if err := os.WriteFile(filepath.Join(wsDir, "WORKSPACE"), nil, 0644); err != nil {
			t.Fatal(err)
		}
		outsideBuildFile := filepath.Join(outsideDir, "BUILD")
		initialContent := `cc_library(name = "lib")` + "\n"
		if err := os.WriteFile(outsideBuildFile, []byte(initialContent), 0644); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outsideBuildFile, filepath.Join(wsDir, "BUILD")); err != nil {
			t.Fatal(err)
		}

		out.Reset()
		errOut.Reset()
		opts := NewOpts()
		opts.RootDir = wsDir
		opts.OutWriter = &out
		opts.ErrWriter = &errOut
		batch := []BuildozerCommand{
			{Commands: []Command{{Command: "add", Args: []string{"deps", "//foo:bar"}}}, Targets: []string{"//:lib"}},
		}
		if got := BuildozerBatch(opts, batch); got != 2 {
			t.Errorf("BuildozerBatch() = %d, want 2 (symlink write blocked); stderr: %s", got, errOut.String())
		}
		got, err := os.ReadFile(outsideBuildFile)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != initialContent {
			t.Errorf("outside BUILD file was modified despite symlink safety:\n%s", string(got))
		}
	})

	t.Run("concurrent_calls_race_free", func(t *testing.T) {
		dirs := make([]string, 4)
		for i := range dirs {
			dirs[i] = setupWorkspace(t, map[string]string{
				"BUILD": `cc_library(name = "a")` + "\n",
			})
		}
		var wg sync.WaitGroup
		for _, dir := range dirs {
			wg.Add(1)
			go func(dir string) {
				defer wg.Done()
				var out, errOut strings.Builder
				opts := NewOpts()
				opts.RootDir = dir
				opts.OutWriter = &out
				opts.ErrWriter = &errOut
				batch := []BuildozerCommand{
					{Commands: []Command{{Command: "add", Args: []string{"tags", "t"}}}, Targets: []string{"//:a"}},
				}
				if got := BuildozerBatch(opts, batch); got != 0 {
					t.Errorf("BuildozerBatch() = %d, want 0; stderr: %s", got, errOut.String())
				}
			}(dir)
		}
		wg.Wait()
	})

	t.Run("multi_file_writers_race_free", func(t *testing.T) {
		files := make(map[string]string)
		var batch []BuildozerCommand
		for _, pkg := range []string{"p1", "p2", "p3", "p4", "p5", "p6", "p7", "p8"} {
			files[pkg+"/BUILD"] = `cc_library(name = "lib")` + "\n"
			batch = append(batch,
				BuildozerCommand{
					Commands: []Command{{Command: "add", Args: []string{"tags", "t"}}},
					Targets:  []string{"//" + pkg + ":lib"},
				},
				BuildozerCommand{
					Commands: []Command{{Command: "print", Args: []string{"missing_attr"}}},
					Targets:  []string{"//" + pkg + ":lib"},
				},
			)
		}
		dir := setupWorkspace(t, files)
		var shared bytes.Buffer
		opts := NewOpts()
		opts.RootDir = dir
		opts.Stdout = true
		opts.OutWriter = &shared
		opts.ErrWriter = &shared
		if got := BuildozerBatch(opts, batch); got != 0 {
			t.Errorf("BuildozerBatch() = %d, want 0; output:\n%s", got, shared.String())
		}
		if !strings.Contains(shared.String(), "has no attribute") {
			t.Errorf("output = %q, want missing attribute warnings", shared.String())
		}
	})
}

func TestParseBuildozerCommands(t *testing.T) {
	t.Run("raw_args", func(t *testing.T) {
		opts := NewOpts()
		got, err := ParseBuildozerCommands(opts, []string{"add deps :x", "set testonly True", "//:a", "//:b"})
		if err != nil {
			t.Fatalf("ParseBuildozerCommands() error: %v", err)
		}
		want := []BuildozerCommand{
			{
				Commands: []Command{
					{Command: "add", Args: []string{"deps", ":x"}},
					{Command: "set", Args: []string{"testonly", "True"}},
				},
				Targets: []string{"//:a", "//:b"},
			},
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("ParseBuildozerCommands() diff (-want +got):\n%s", diff)
		}
	})

	t.Run("nil_opts", func(t *testing.T) {
		got, err := ParseBuildozerCommands(nil, []string{"add deps :x", "//:a"})
		if err != nil {
			t.Fatalf("ParseBuildozerCommands(nil, ...) error: %v", err)
		}
		want := []BuildozerCommand{
			{
				Commands: []Command{
					{Command: "add", Args: []string{"deps", ":x"}},
				},
				Targets: []string{"//:a"},
			},
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("ParseBuildozerCommands(nil, ...) diff (-want +got):\n%s", diff)
		}
	})

	t.Run("commands_file_and_wildcard", func(t *testing.T) {
		cmdFile := filepath.Join(t.TempDir(), "cmds.txt")
		content := "# comment\nadd deps :x|set testonly True|//:a\nremove tags foo|*\n"
		if err := os.WriteFile(cmdFile, []byte(content), 0644); err != nil {
			t.Fatalf("os.WriteFile() failed: %v", err)
		}
		opts := NewOpts()
		opts.CommandsFiles = []string{cmdFile}
		got, err := ParseBuildozerCommands(opts, []string{"//:b", "//:c"})
		if err != nil {
			t.Fatalf("ParseBuildozerCommands() error: %v", err)
		}
		want := []BuildozerCommand{
			{
				Commands: []Command{
					{Command: "add", Args: []string{"deps", ":x"}},
					{Command: "set", Args: []string{"testonly", "True"}},
				},
				Targets: []string{"//:a"},
			},
			{
				Commands: []Command{
					{Command: "remove", Args: []string{"tags", "foo"}},
				},
				Targets: []string{"//:b", "//:c"},
			},
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("ParseBuildozerCommands() diff (-want +got):\n%s", diff)
		}
	})

	t.Run("errors", func(t *testing.T) {
		t.Run("too_few_args", func(t *testing.T) {
			opts := NewOpts()
			if _, err := ParseBuildozerCommands(opts, []string{"add deps", "//:a"}); err == nil {
				t.Errorf("ParseBuildozerCommands() succeeded, want error")
			}
		})
		t.Run("unknown_command", func(t *testing.T) {
			opts := NewOpts()
			if _, err := ParseBuildozerCommands(opts, []string{"add_deps bar", "//:a"}); err == nil {
				t.Errorf("ParseBuildozerCommands() succeeded, want error")
			}
		})
		t.Run("malformed_args", func(t *testing.T) {
			for _, args := range [][]string{
				{"set kind", "//:a"},
				{"set srcs:expr", "//:a"},
				{"set_if_absent srcs:expr", "//:a"},
				{"use_repo_add dev @repo//ext.bzl", "//MODULE.bazel:all"},
				{"use_repo_remove dev @repo//ext.bzl", "//MODULE.bazel:all"},
			} {
				var ue usageError
				if _, err := ParseBuildozerCommands(NewOpts(), args); !errors.As(err, &ue) {
					t.Errorf("ParseBuildozerCommands(%q) err = %v, want usageError", args, err)
				}
			}
		})
		t.Run("missing_target", func(t *testing.T) {
			if _, err := ParseBuildozerCommands(NewOpts(), []string{"add deps :x"}); err == nil {
				t.Errorf("ParseBuildozerCommands(missing raw target) succeeded, want error")
			}
			cmdFile := filepath.Join(t.TempDir(), "cmds.txt")
			if err := os.WriteFile(cmdFile, []byte("set testonly True|*\n"), 0644); err != nil {
				t.Fatalf("os.WriteFile() failed: %v", err)
			}
			opts := NewOpts()
			opts.CommandsFiles = []string{cmdFile}
			if _, err := ParseBuildozerCommands(opts, nil); err == nil {
				t.Errorf("ParseBuildozerCommands(wildcard without args) succeeded, want error")
			}
		})
		t.Run("missing_command_file", func(t *testing.T) {
			opts := NewOpts()
			opts.CommandsFiles = []string{filepath.Join(t.TempDir(), "missing.txt")}
			if _, err := ParseBuildozerCommands(opts, nil); err == nil {
				t.Errorf("ParseBuildozerCommands() succeeded, want error")
			}
		})
	})
}
