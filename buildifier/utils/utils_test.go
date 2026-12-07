/*
Copyright 2020 Google LLC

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

package utils

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

func TestIsStarlarkFile(t *testing.T) {
	tests := []struct {
		filename string
		ok       bool
	}{
		{
			filename: "BUILD",
			ok:       true,
		},
		{
			filename: "BUILD.bazel",
			ok:       true,
		},
		{
			filename: "BUILD.oss",
			ok:       true,
		},
		{
			filename: "BUILD.foo.bazel",
			ok:       true,
		},
		{
			filename: "BUILD.foo.oss",
			ok:       true,
		},
		{
			filename: "build.foo.bazel",
			ok:       true,
		},
		{
			filename: "foo.BUILD.bazel",
			ok:       true,
		},
		{
			filename: "foo.BUILD",
			ok:       true,
		},
		{
			filename: "build.foo.oss",
			ok:       false,
		},
		{
			filename: "build.oss",
			ok:       false,
		},
		{
			filename: "WORKSPACE",
			ok:       true,
		},
		{
			filename: "WORKSPACE.bazel",
			ok:       true,
		},
		{
			filename: "WORKSPACE.oss",
			ok:       true,
		},
		{
			filename: "WORKSPACE.foo.bazel",
			ok:       true,
		},
		{
			filename: "WORKSPACE.foo.oss",
			ok:       true,
		},
		{
			filename: "workspace.foo.bazel",
			ok:       true,
		},
		{
			filename: "workspace.foo.oss",
			ok:       false,
		},
		{
			filename: "workspace.oss",
			ok:       false,
		},
		{
			filename: "build.gradle",
			ok:       false,
		},
		{
			filename: "workspace.xml",
			ok:       false,
		},
		{
			filename: "foo.bzl",
			ok:       true,
		},
		{
			filename: "foo.BZL",
			ok:       false,
		},
		{
			filename: "build.bzl",
			ok:       true,
		},
		{
			filename: "workspace.sky",
			ok:       true,
		},
		{
			filename: "foo.star",
			ok:       true,
		},
		{
			filename: "foo.bar",
			ok:       false,
		},
		{
			filename: "foo.build",
			ok:       false,
		},
		{
			filename: "foo.workspace",
			ok:       false,
		},
		{
			filename: "MODULE.bazel",
			ok:       true,
		},
		{
			filename: "my.MODULE.bazel",
			ok:       true,
		},
		{
			filename: "MODULE.bazel.other",
			ok:       false,
		},
		{
			filename: "foo.bazel",
			ok:       true,
		},
		{
			filename: "REPO.bazel",
			ok:       true,
		},
	}

	for _, tc := range tests {
		if isStarlarkFile(tc.filename) != tc.ok {
			t.Errorf("Wrong result for %q, want %t", tc.filename, tc.ok)
		}
	}
}

func TestExpandDirectoriesRespectsBazelignore(t *testing.T) {
	tmp := t.TempDir()
	for name, content := range map[string]string{
		"MODULE.bazel":                    "",
		".bazelignore":                    "ignored\na/ignored\n",
		"REPO.bazel":                      `ignore_directories(["**/node_modules"])`,
		"BUILD":                           "",
		"a/BUILD":                         "",
		"a/defs.bzl":                      "",
		"a/ignored/BUILD":                 "",
		"a/b/node_modules/BUILD":          "",
		"a/b/node_modules_extra/BUILD":    "",
		"ignored/BUILD":                   "",
		"ignored/sub/BUILD":               "",
		"node_modules/pkg/defs.bzl":       "",
		"not_ignored/ignored/BUILD.bazel": "",
	} {
		path := filepath.Join(tmp, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name               string
		args               []string
		respectBazelignore bool
		want               []string
	}{
		{
			name:               "respect bazelignore",
			args:               []string{tmp},
			respectBazelignore: true,
			want: []string{
				"BUILD",
				"MODULE.bazel",
				"REPO.bazel",
				"a/BUILD",
				"a/b/node_modules_extra/BUILD",
				"a/defs.bzl",
				"not_ignored/ignored/BUILD.bazel",
			},
		},
		{
			name:               "ignore bazelignore",
			args:               []string{tmp},
			respectBazelignore: false,
			want: []string{
				"BUILD",
				"MODULE.bazel",
				"REPO.bazel",
				"a/BUILD",
				"a/b/node_modules/BUILD",
				"a/b/node_modules_extra/BUILD",
				"a/defs.bzl",
				"a/ignored/BUILD",
				"ignored/BUILD",
				"ignored/sub/BUILD",
				"node_modules/pkg/defs.bzl",
				"not_ignored/ignored/BUILD.bazel",
			},
		},
		{
			name:               "subdirectory argument",
			args:               []string{filepath.Join(tmp, "a")},
			respectBazelignore: true,
			want: []string{
				"a/BUILD",
				"a/b/node_modules_extra/BUILD",
				"a/defs.bzl",
			},
		},
		{
			name:               "explicitly passed ignored directory",
			args:               []string{filepath.Join(tmp, "ignored")},
			respectBazelignore: true,
			want:               []string{},
		},
		{
			name:               "directory inside an ignored directory",
			args:               []string{filepath.Join(tmp, "ignored", "sub")},
			respectBazelignore: true,
			want:               []string{},
		},
		{
			name:               "explicitly passed ignored directory without bazelignore",
			args:               []string{filepath.Join(tmp, "ignored")},
			respectBazelignore: false,
			want: []string{
				"ignored/BUILD",
				"ignored/sub/BUILD",
			},
		},
		{
			name:               "explicitly passed ignored file",
			args:               []string{filepath.Join(tmp, "ignored", "BUILD")},
			respectBazelignore: true,
			want: []string{
				"ignored/BUILD",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files, err := ExpandDirectories(&tt.args, tt.respectBazelignore)
			if err != nil {
				t.Fatal(err)
			}
			got := []string{}
			for _, f := range files {
				rel, err := filepath.Rel(tmp, f)
				if err != nil {
					t.Fatal(err)
				}
				got = append(got, filepath.ToSlash(rel))
			}
			sort.Strings(got)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ExpandDirectories(%q, %v) = %q, want %q", tt.args, tt.respectBazelignore, got, tt.want)
			}
		})
	}
}

func TestExpandDirectoriesBazelignoreError(t *testing.T) {
	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, "MODULE.bazel"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "REPO.bazel"), []byte(`ignore_directories(["foo"`), 0644); err != nil {
		t.Fatal(err)
	}

	args := []string{tmp}
	if _, err := ExpandDirectories(&args, true); err == nil {
		t.Errorf("ExpandDirectories(%q, true) succeeded, want error for malformed REPO.bazel", args)
	}
	if _, err := ExpandDirectories(&args, false); err != nil {
		t.Errorf("ExpandDirectories(%q, false) returned error: %v", args, err)
	}
}
