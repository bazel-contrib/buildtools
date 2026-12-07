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
	"time"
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
		warnings []string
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
			name:     "non-literal entries are skipped with a warning",
			repo:     `ignore_directories(["foo", BAR, "baz" + "qux"])`,
			expected: []string{"foo"},
			warnings: []string{
				"REPO.bazel:1:28: ignore_directories() entry is not a string literal and cannot be evaluated; directories it matches will not be skipped",
				"REPO.bazel:1:33: ignore_directories() entry is not a string literal and cannot be evaluated; directories it matches will not be skipped",
			},
		},
		{
			name:     "non-literal list is skipped with a warning",
			repo:     `ignore_directories(["vendor"] + ["generated"])`,
			expected: []string{},
			warnings: []string{
				"REPO.bazel:1:20: ignore_directories() argument is not a list literal and cannot be evaluated; directories it lists will not be skipped",
			},
		},
		{
			name: "variable reference is skipped with a warning",
			repo: `DIRS = ["vendor"]

ignore_directories(dirs = DIRS)`,
			expected: []string{},
			warnings: []string{
				"REPO.bazel:3:27: ignore_directories() argument is not a list literal and cannot be evaluated; directories it lists will not be skipped",
			},
		},
		{
			name:     "unknown keyword argument is skipped with a warning",
			repo:     `ignore_directories(paths = ["foo"])`,
			expected: []string{},
			warnings: []string{
				"REPO.bazel:1:20: unknown argument to ignore_directories() is not supported; directories it lists will not be skipped",
			},
		},
		{
			name:     "invalid patterns are skipped with a warning",
			repo:     `ignore_directories(["", "/abs", "foo/", "./foo", "a/../b", "a**", "ok/**"])`,
			expected: []string{"ok/**"},
			warnings: []string{
				`REPO.bazel:1:21: invalid ignore_directories() pattern "": pattern cannot be empty; directories it matches will not be skipped`,
				`REPO.bazel:1:25: invalid ignore_directories() pattern "/abs": pattern cannot be absolute; directories it matches will not be skipped`,
				`REPO.bazel:1:33: invalid ignore_directories() pattern "foo/": empty segment not permitted; directories it matches will not be skipped`,
				`REPO.bazel:1:41: invalid ignore_directories() pattern "./foo": segment "." not permitted; directories it matches will not be skipped`,
				`REPO.bazel:1:50: invalid ignore_directories() pattern "a/../b": segment ".." not permitted; directories it matches will not be skipped`,
				`REPO.bazel:1:60: invalid ignore_directories() pattern "a**": recursive wildcard must be its own segment; directories it matches will not be skipped`,
			},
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

			got, warnings, err := readIgnoreDirectories(filename)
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
			var relWarnings []string
			for _, w := range warnings {
				relWarnings = append(relWarnings, strings.TrimPrefix(w, testDir+string(filepath.Separator)))
			}
			if !reflect.DeepEqual(relWarnings, tt.warnings) {
				t.Errorf("readIgnoreDirectories() warnings = %q, want %q", relWarnings, tt.warnings)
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
			name:  "star matches empty string",
			path:  "foo",
			globs: []string{"foo*"},
			want:  true,
		},
		{
			name:  "several stars in segment",
			path:  "a-b-c-d",
			globs: []string{"a*b*d"},
			want:  true,
		},
		{
			name:  "several stars in segment no match",
			path:  "a-b-c",
			globs: []string{"a*b*d"},
			want:  false,
		},
		{
			name:  "brackets are literal",
			path:  "foo[1]",
			globs: []string{"foo[1]"},
			want:  true,
		},
		{
			name:  "brackets are not a character class",
			path:  "foo1",
			globs: []string{"foo[1]"},
			want:  false,
		},
		{
			name:  "backslash is literal",
			path:  `a\b`,
			globs: []string{`a\b`},
			want:  true,
		},
		{
			name:  "star matches leading dot",
			path:  ".cache",
			globs: []string{"*"},
			want:  true,
		},
		{
			name:  "double star matches leading dot",
			path:  "a/.cache",
			globs: []string{"**"},
			want:  true,
		},
		{
			name:  "double star and literal match leading dot",
			path:  "a/.cache",
			globs: []string{"**/.cache"},
			want:  true,
		},
		{
			name:  "wildcard prefix does not match leading dot",
			path:  ".cache",
			globs: []string{"*cache"},
			want:  false,
		},
		{
			name:  "question mark does not match leading dot",
			path:  ".cache",
			globs: []string{"?cache"},
			want:  false,
		},
		{
			name:  "explicit leading dot matches",
			path:  ".cache",
			globs: []string{".c*"},
			want:  true,
		},
		{
			name:  "pattern inside dot directory",
			path:  ".config/tmp",
			globs: []string{".config/*"},
			want:  true,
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

func TestIsIgnoredManyDoubleStars(t *testing.T) {
	// Without memoization, matching this pattern against this path explores
	// hundreds of millions of ways to place the "**" segments.
	glob := strings.Repeat("**/a/", 10) + "missing"
	path := strings.TrimSuffix(strings.Repeat("a/", 40), "/")
	r := &IgnoreRules{globs: []string{glob}}

	done := make(chan bool, 1)
	go func() { done <- r.IsIgnored(path) }()
	select {
	case got := <-done:
		if got {
			t.Errorf("IsIgnored(%q) with glob %q = true, want false", path, glob)
		}
	case <-time.After(10 * time.Second):
		t.Fatalf("IsIgnored(%q) with glob %q did not finish", path, glob)
	}

	// The same pattern still matches when the final segment is present.
	if path := path + "/missing"; !r.IsIgnored(path) {
		t.Errorf("IsIgnored(%q) with glob %q = false, want true", path, glob)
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
