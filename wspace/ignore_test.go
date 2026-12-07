/*
Copyright 2026 Google LLC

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

package wspace

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func TestReadBazelignore(t *testing.T) {
	tests := []struct {
		name        string
		bazelignore string
		expected    []string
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
			testDir := t.TempDir()
			filename := filepath.Join(testDir, ".bazelignore")
			if tt.bazelignore != "" {
				if err := os.WriteFile(filename, []byte(tt.bazelignore), 0644); err != nil {
					t.Fatal(err)
				}
			}

			got, err := readBazelignore(filename)
			if err != nil {
				t.Fatalf("readBazelignore() returned error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("readBazelignore() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestReadIgnoreDirectories(t *testing.T) {
	tests := []struct {
		name     string
		repo     string
		expected []string
		wantErr  bool
	}{
		{
			name:     "positional argument",
			repo:     `ignore_directories(["foo", "**/node_modules"])`,
			expected: []string{"foo", "**/node_modules"},
		},
		{
			name:     "keyword argument",
			repo:     `ignore_directories(dirs = ["foo/*"])`,
			expected: []string{"foo/*"},
		},
		{
			name: "other statements",
			repo: `repo(default_visibility = ["//visibility:public"])

ignore_directories(["foo"])`,
			expected: []string{"foo"},
		},
		{
			name:     "non-literal entries are skipped",
			repo:     `ignore_directories(["foo", BAR, "baz" + "qux"])`,
			expected: []string{"foo"},
		},
		{
			name:     "no ignore_directories",
			repo:     `repo(default_visibility = ["//visibility:public"])`,
			expected: []string{},
		},
		{
			name:    "parse error",
			repo:    `ignore_directories(["foo"`,
			wantErr: true,
		},
		{
			name:     "no file",
			repo:     "",
			expected: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testDir := t.TempDir()
			filename := filepath.Join(testDir, "REPO.bazel")
			if tt.repo != "" {
				if err := os.WriteFile(filename, []byte(tt.repo), 0644); err != nil {
					t.Fatal(err)
				}
			}

			got, err := readIgnoreDirectories(filename)
			if tt.wantErr {
				if err == nil {
					t.Errorf("readIgnoreDirectories() = %v, want error", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("readIgnoreDirectories() returned error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("readIgnoreDirectories() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestIsIgnored(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		prefixes []string
		globs    []string
		want     bool
	}{
		{
			name:     "prefix exact match",
			path:     "foo",
			prefixes: []string{"foo"},
			want:     true,
		},
		{
			name:     "prefix subdirectory",
			path:     "foo/bar",
			prefixes: []string{"foo"},
			want:     true,
		},
		{
			name:     "similar prefix but not directory",
			path:     "foobar",
			prefixes: []string{"foo"},
			want:     false, // Should not ignore "foobar" when only "foo" is ignored
		},
		{
			name:     "matched with multiple prefixes",
			path:     "foobar",
			prefixes: []string{"foo2", "foobar", "baz"},
			want:     true,
		},
		{
			name:     "no prefix match",
			path:     "bar",
			prefixes: []string{"foo", "baz"},
			want:     false,
		},
		{
			name:  "glob literal",
			path:  "foo",
			globs: []string{"foo"},
			want:  true,
		},
		{
			name:  "glob literal subdirectory",
			path:  "foo/bar",
			globs: []string{"foo"},
			want:  true,
		},
		{
			name:  "glob literal similar prefix",
			path:  "foobar",
			globs: []string{"foo"},
			want:  false,
		},
		{
			name:  "double star at top level",
			path:  "node_modules",
			globs: []string{"**/node_modules"},
			want:  true,
		},
		{
			name:  "double star nested",
			path:  "a/b/node_modules",
			globs: []string{"**/node_modules"},
			want:  true,
		},
		{
			name:  "double star inside ignored directory",
			path:  "a/node_modules/pkg",
			globs: []string{"**/node_modules"},
			want:  true,
		},
		{
			name:  "double star no match",
			path:  "a/node_modules_extra",
			globs: []string{"**/node_modules"},
			want:  false,
		},
		{
			name:  "star matches one segment",
			path:  "foo/x",
			globs: []string{"foo/*"},
			want:  true,
		},
		{
			name:  "star does not match parent",
			path:  "foo",
			globs: []string{"foo/*"},
			want:  false,
		},
		{
			name:  "star in segment",
			path:  "out-debug",
			globs: []string{"out-*"},
			want:  true,
		},
		{
			name:  "trailing double star",
			path:  "foo/a/b",
			globs: []string{"foo/**"},
			want:  true,
		},
		{
			name:  "question mark",
			path:  "a1/b",
			globs: []string{"a?/b"},
			want:  true,
		},
		{
			name:  "question mark no match",
			path:  "a12/b",
			globs: []string{"a?/b"},
			want:  false,
		},
		{
			name:  "root is never ignored",
			path:  ".",
			globs: []string{"**"},
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &IgnoreRules{prefixes: tt.prefixes, globs: tt.globs}
			if got := r.IsIgnored(tt.path); got != tt.want {
				t.Errorf("IsIgnored(%q) with prefixes %v and globs %v = %v, want %v",
					tt.path, tt.prefixes, tt.globs, got, tt.want)
			}
		})
	}
}

func TestIsIgnoredPath(t *testing.T) {
	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, ".bazelignore"), []byte("foo\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "REPO.bazel"), []byte(`ignore_directories(["**/bar"])`), 0644); err != nil {
		t.Fatal(err)
	}
	r, err := LoadIgnoreRules(tmp)
	if err != nil {
		t.Fatal(err)
	}

	for path, want := range map[string]bool{
		filepath.Join(tmp, "foo"):        true,
		filepath.Join(tmp, "foo", "baz"): true,
		filepath.Join(tmp, "a", "bar"):   true,
		filepath.Join(tmp, "a", "baz"):   false,
		filepath.Join(tmp, "foobar"):     false,
		tmp:                              false,
	} {
		if got := r.IsIgnoredPath(tmp, path); got != want {
			t.Errorf("IsIgnoredPath(%q) = %v, want %v", path, got, want)
		}
	}

	var nilRules *IgnoreRules
	if nilRules.IsIgnoredPath(tmp, filepath.Join(tmp, "foo")) {
		t.Errorf("nil IgnoreRules should not ignore anything")
	}
}

func TestLoadIgnoreRulesMissingFiles(t *testing.T) {
	r, err := LoadIgnoreRules(t.TempDir())
	if err != nil {
		t.Fatalf("LoadIgnoreRules() returned error: %v", err)
	}
	if r.IsIgnored("foo") {
		t.Errorf("IsIgnored(%q) = true with no ignore files, want false", "foo")
	}
}

func TestLoadIgnoreRulesReportsBothErrors(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, ".bazelignore"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "REPO.bazel"), []byte(`ignore_directories(["foo"`), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := LoadIgnoreRules(dir)
	if err == nil {
		t.Fatal("LoadIgnoreRules() succeeded, want error")
	}
	for _, name := range []string{".bazelignore", "REPO.bazel"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("LoadIgnoreRules() error %q does not mention %s", err, name)
		}
	}
}

func TestLoadIgnoreRulesErrors(t *testing.T) {
	tests := []struct {
		name  string
		setup func(t *testing.T, dir string)
	}{
		{
			name: ".bazelignore is a directory",
			setup: func(t *testing.T, dir string) {
				if err := os.Mkdir(filepath.Join(dir, ".bazelignore"), 0755); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: ".bazelignore is unreadable",
			setup: func(t *testing.T, dir string) {
				if runtime.GOOS == "windows" || os.Geteuid() == 0 {
					t.Skip("file permissions are not enforced")
				}
				if err := os.WriteFile(filepath.Join(dir, ".bazelignore"), []byte("foo\n"), 0000); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: ".bazelignore line too long",
			setup: func(t *testing.T, dir string) {
				data := []byte(strings.Repeat("a", 1<<17) + "\nfoo\n")
				if err := os.WriteFile(filepath.Join(dir, ".bazelignore"), data, 0644); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "REPO.bazel is a directory",
			setup: func(t *testing.T, dir string) {
				if err := os.Mkdir(filepath.Join(dir, "REPO.bazel"), 0755); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "REPO.bazel parse error",
			setup: func(t *testing.T, dir string) {
				if err := os.WriteFile(filepath.Join(dir, "REPO.bazel"), []byte(`ignore_directories(["foo"`), 0644); err != nil {
					t.Fatal(err)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			tt.setup(t, dir)
			if r, err := LoadIgnoreRules(dir); err == nil {
				t.Errorf("LoadIgnoreRules() = %v, want error", r)
			}
		})
	}
}
