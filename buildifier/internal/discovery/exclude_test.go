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

package discovery

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/bazel-contrib/buildtools/v10/wspace"
)

func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for filename, content := range files {
		path := filepath.Join(root, filepath.FromSlash(filename))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// skipInsideWorkspace skips tests that need a directory outside any workspace,
// which an unsandboxed test run may not provide.
func skipInsideWorkspace(t *testing.T, dir string) {
	t.Helper()
	if root, _ := wspace.FindWorkspaceRoot(dir); root != "" {
		t.Skipf("%s is inside the workspace %s", dir, root)
	}
}

// captureWarnings collects the warnings printed during the test.
func captureWarnings(t *testing.T) *bytes.Buffer {
	t.Helper()
	previous := warnings
	buffer := &bytes.Buffer{}
	warnings = buffer
	t.Cleanup(func() { warnings = previous })
	return buffer
}

func TestExcluderMatchesGlobSyntax(t *testing.T) {
	root := t.TempDir()
	for _, tc := range []struct {
		pattern string
		path    string
		want    bool
	}{
		{"vendor", "vendor", true},
		{"vendor", "a/vendor", false},
		{"vendor/", "vendor", false},
		{"vendor/", "vendor/BUILD", true},
		{"**/build/", "pkg/build", false},
		{"**/build/", "pkg/build/defs.bzl", true},
		{"**/node_modules", "node_modules", true},
		{"**/node_modules", "a/b/node_modules", true},
		{"**/node_modules", "a/node_modules_x", false},
		{"vendor/*", "vendor/x", true},
		{"vendor/*", "vendor/x/y", true},
		{"*.bzl", "defs.bzl", true},
		{"*.bzl", "pkg/defs.bzl", false},
		{"a/**/b.bzl", "a/b.bzl", true},
		{"a/**/b.bzl", "a/x/y/b.bzl", true},
		{"**/**/b.bzl", "b.bzl", true},
		{"**/**/b.bzl", "a/b.bzl", true},
		{"**/lib/**/end.bzl", "lib/a/lib/end.bzl", true},
		{"**/lib/**/end.bzl", "a/lib/b/end.star", false},
		{"**/lib/pkg/*.bzl", "lib/lib/pkg/source.bzl", true},
		{"a/**", "a", true},
		{"a/**", "a/x/y", true},
		{"**", "anything/at/all", true},
		{"web/pages/[id]/**", "web/pages/[id]/index.bzl", true},
		{"web/pages/[id]/**", "web/pages/i/index.bzl", false},
		{"vendor/[ab", "vendor/[ab", true},
		{`pkg/back\slash?`, `pkg/back\slash1`, true},
		{`pkg/back\`, `pkg/back\`, true},
		{"?.bzl", "a.bzl", true},
		{"?.bzl", "ab.bzl", false},
		// A leading dot must be matched explicitly, except by a bare wildcard.
		{"*", ".cache", true},
		{".*", ".cache", true},
		{"*cache", ".cache", false},
		{"?cache", ".cache", false},
		{"**/out", ".hidden/out", true},
		{"**/*_out", "pkg/.x_out", false},
		{"**/.*_out", "pkg/.x_out", true},
	} {
		e, err := newExcluder(root, []string{tc.pattern}, false)
		if err != nil {
			t.Fatalf("newExcluder(%q) returned error: %v", tc.pattern, err)
		}
		if got := e.Excluded(tc.path, false); got != tc.want {
			t.Errorf("pattern %q, path %q: excluded = %t, want %t", tc.pattern, tc.path, got, tc.want)
		}
	}
}

func TestExcluderNeverExcludesTheRoot(t *testing.T) {
	root := t.TempDir()
	e, err := newExcluder(root, []string{"**"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if e.Excluded(".", true) {
		t.Error("the root itself is excluded")
	}
}

func TestExcluderRejectsInvalidPatterns(t *testing.T) {
	for _, pattern := range []string{"", "/abs", "a//b", "./a", "a/../b", "a**", "**b/c"} {
		if _, err := newExcluder(t.TempDir(), []string{pattern}, false); err == nil {
			t.Errorf("newExcluder(%q) succeeded, want an error", pattern)
		} else if !strings.Contains(err.Error(), "invalid exclude pattern") {
			t.Errorf("newExcluder(%q) error = %v, want an invalid exclude pattern error", pattern, err)
		}
	}
}

func TestExcluderRespectsBazelignoreAndIgnoreDirectories(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		".bazelignore": "# comment\n\nignored\n./pkg//discard/.././dotted/\n../sibling\n..\n.cache\nlit[ab]\n",
		"REPO.bazel":   "ignore_directories([\"**/node_modules\", \"vendor/*\", \"web/[id]\", \"*_out\"])\n",
	})
	respecting, err := newExcluder(root, []string{"vendor/*.bzl"}, true)
	if err != nil {
		t.Fatal(err)
	}
	withoutIgnores, err := newExcluder(root, []string{"vendor/*.bzl"}, false)
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		path               string
		isDir              bool
		want               bool
		wantWithoutIgnores bool
	}{
		{"ignored", true, true, false},
		{"ignored", false, false, false},
		{"pkg/dotted", true, true, false},
		// Entries outside the workspace are skipped.
		{"sibling", true, false, false},
		{".cache", true, true, false},
		// .bazelignore entries are literal paths.
		{"lit[ab]", true, true, false},
		{"lita", true, false, false},
		{"x_out", true, true, false},
		{".x_out", true, false, false},
		{"web/[id]", true, true, false},
		{"web/i", true, false, false},
		{"pkg/node_modules", true, true, false},
		{"pkg/ignored", true, false, false},
		{"vendor/pkg", true, true, false},
		{"vendor/pkg/BUILD", false, true, false},
		{"vendor/BUILD.bazel", false, false, false},
		// The -exclude pattern applies either way.
		{"vendor/defs.bzl", false, true, true},
	} {
		if got := respecting.Excluded(tc.path, tc.isDir); got != tc.want {
			t.Errorf("path %q, isDir=%t: excluded = %t, want %t", tc.path, tc.isDir, got, tc.want)
		}
		if got := withoutIgnores.Excluded(tc.path, tc.isDir); got != tc.wantWithoutIgnores {
			t.Errorf("path %q, isDir=%t: excluded without ignores = %t, want %t", tc.path, tc.isDir, got, tc.wantWithoutIgnores)
		}
	}
}

func TestBazelignoreWildcardCharactersAreLiteral(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows rejects these names in .bazelignore")
	}
	root := t.TempDir()
	writeFiles(t, root, map[string]string{".bazelignore": "lit*eral\nlit[?]\\*\n"})
	e, err := newExcluder(root, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path string
		want bool
	}{
		{"lit*eral", true},
		{"litteral", false},
		{`lit[?]\*`, true},
		{`lit[?]\x`, false},
	} {
		if got := e.Excluded(tc.path, true); got != tc.want {
			t.Errorf("path %q: excluded = %t, want %t", tc.path, got, tc.want)
		}
	}
}

func TestCleanIgnoredPath(t *testing.T) {
	const (
		skipped  = ""
		rejected = "<error>"
	)
	for _, tc := range []struct {
		line        string
		want        string
		wantWindows string
	}{
		{"./a//b/", "a/b", "a/b"},
		{"with space/sub", "with space/sub", "with space/sub"},
		{".", skipped, skipped},
		{"../sibling", skipped, skipped},
		{"/abs", rejected, rejected},
		// A backslash is a separator on Windows only.
		{`third_party\vendor`, `third_party\vendor`, "third_party/vendor"},
		{`third_party\vendor\`, `third_party\vendor\`, "third_party/vendor"},
		{`..\sibling`, `..\sibling`, skipped},
		{`\abs`, `\abs`, rejected},
		{`C:\out`, `C:\out`, rejected},
		{"C:/out", "C:/out", rejected},
		// A drive may prefix a relative path.
		{"C:foo", "C:foo", "C:foo"},
		// Windows rejects some characters and trailing spaces in names.
		{"lit*eral", "lit*eral", rejected},
		{`lit[?]\*`, `lit[?]\*`, rejected},
		{"a?b", "a?b", rejected},
		{"a<b", "a<b", rejected},
		{"a>b", "a>b", rejected},
		{"ab:c", "ab:c", rejected},
		{"a|b", "a|b", rejected},
		{`a"b`, `a"b`, rejected},
		{"a\tb", "a\tb", rejected},
		{"dir /sub", "dir /sub", rejected},
	} {
		got, err := cleanIgnoredPath(tc.line, false)
		if err != nil {
			got = rejected
		}
		if got != tc.want {
			t.Errorf("cleanIgnoredPath(%q) = %q, %v; want %q", tc.line, got, err, tc.want)
		}

		got, err = cleanIgnoredPath(tc.line, true)
		if err != nil {
			got = rejected
		}
		if got != tc.wantWindows {
			t.Errorf("cleanIgnoredPath(%q) on Windows = %q, %v; want %q", tc.line, got, err, tc.wantWindows)
		}
	}
}

func TestInvalidWindowsBazelignoreEntryNamesItsFile(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{".bazelignore": "vendor\nlit*eral\n"})
	filename := filepath.Join(root, ".bazelignore")
	_, err := readBazelignore(filename, true)
	want := filename + `: "lit*eral" contains '*', which is invalid in a Windows path`
	if err == nil || err.Error() != want {
		t.Errorf("readBazelignore on Windows returned %v, want %s", err, want)
	}
	got, err := readBazelignore(filename, false)
	if want := []string{"vendor", "lit*eral"}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("readBazelignore elsewhere returned %q, %v; want %q", got, err, want)
	}
}

func TestAbsoluteBazelignoreEntryIsAnError(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{".bazelignore": "vendor\n/abs/out\n"})
	_, err := newExcluder(root, nil, true)
	want := filepath.Join(root, ".bazelignore") + `: "/abs/out" cannot be an absolute path`
	if err == nil || err.Error() != want {
		t.Errorf("newExcluder returned %v, want %s", err, want)
	}
}

func TestInvalidIgnorePatternNamesItsFile(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"REPO.bazel": "ignore_directories([\"\"])\n"})
	_, err := newExcluder(root, nil, true)
	if err == nil || !strings.HasPrefix(err.Error(), filepath.Join(root, "REPO.bazel")+": invalid ") {
		t.Errorf("newExcluder returned %v, want an error naming REPO.bazel", err)
	}
}

func TestExpandDirectoriesExcludes(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"MODULE.bazel":                "",
		"BUILD":                       "",
		"included/defs.bzl":           "",
		"excluded/direct.bzl":         "",
		"excluded/nested/BUILD.bazel": "",
		"other/skip.sky":              "",
		"other/keep.star":             "",
	})
	t.Chdir(root)

	output := captureWarnings(t)
	files, err := ExpandDirectories([]string{"."}, []string{"excluded", "**/skip.sky"}, true)
	if err != nil {
		t.Fatal(err)
	}
	if output.Len() != 0 {
		t.Errorf("exclusions met during the walk printed %q", output)
	}
	want := []string{"BUILD", "MODULE.bazel", filepath.Join("included", "defs.bzl"), filepath.Join("other", "keep.star")}
	if !reflect.DeepEqual(files, want) {
		t.Errorf("ExpandDirectories() = %q, want %q", files, want)
	}
}

func TestExcludedDirectoriesAreNotRead(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires Unix directory permissions")
	}
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"MODULE.bazel": "", "unreadable/BUILD": ""})
	unreadable := filepath.Join(root, "unreadable")
	if err := os.Chmod(unreadable, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(unreadable, 0o755) })
	if _, err := os.ReadDir(unreadable); !os.IsPermission(err) {
		t.Skip("directory permissions are not enforced for the current user")
	}
	t.Chdir(root)

	files, err := ExpandDirectories([]string{"."}, []string{"unreadable"}, false)
	if want := []string{"MODULE.bazel"}; err != nil || !reflect.DeepEqual(files, want) {
		t.Errorf("ExpandDirectories with excluded directory = %q, %v; want %q, nil", files, err, want)
	}
	if _, err := ExpandDirectories([]string{"."}, []string{"somewhere_else"}, false); !os.IsPermission(err) {
		t.Errorf("ExpandDirectories with included directory returned %v, want a permission error", err)
	}
}

func TestExpandDirectoriesExcludesRelativeToTheWorkspaceRoot(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"MODULE.bazel":             "",
		"pkg/BUILD":                "",
		"pkg/excluded/BUILD.bazel": "",
	})
	t.Chdir(filepath.Join(root, "pkg"))

	files, err := ExpandDirectories([]string{"."}, []string{"pkg/excluded"}, true)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"BUILD"}; !reflect.DeepEqual(files, want) {
		t.Errorf("ExpandDirectories() = %q, want %q", files, want)
	}
}

func TestExcludedSubtreeAtDifferentStartingPaths(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"MODULE.bazel":               "",
		".bazelignore":               "vendor\n",
		"vendor/nested/BUILD":        "",
		"pkg/generated/nested/BUILD": "",
		"pkg/keep.bzl":               "",
	})
	for _, tc := range []struct {
		wd  string
		arg string
	}{
		{".", "vendor"},
		{".", "vendor/nested"},
		{"vendor/nested", "."},
		{"vendor", "nested/BUILD"},
		{"pkg", "generated/nested"},
		{"pkg/generated/nested", "BUILD"},
		{"pkg", "keep.bzl"},
	} {
		t.Run(tc.wd+"/"+tc.arg, func(t *testing.T) {
			t.Chdir(filepath.Join(root, filepath.FromSlash(tc.wd)))
			output := captureWarnings(t)
			arg := filepath.FromSlash(tc.arg)
			files, err := ExpandDirectories([]string{arg}, []string{"pkg/generated", "pkg/keep.bzl"}, true)
			if err != nil {
				t.Fatal(err)
			}
			if len(files) != 0 {
				t.Errorf("discovered excluded files %q", files)
			}
			if want := "buildifier: warning: skipping excluded path " + arg + "\n"; output.String() != want {
				t.Errorf("warnings = %q, want %q", output, want)
			}
		})
	}
}

func TestNoWarningWithoutExclusions(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"MODULE.bazel": "",
		".bazelignore": "vendor\n",
		"vendor/BUILD": "",
	})
	t.Chdir(root)
	output := captureWarnings(t)
	files, err := ExpandDirectories([]string{"vendor"}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{filepath.Join("vendor", "BUILD")}; !reflect.DeepEqual(files, want) || output.Len() != 0 {
		t.Errorf("ExpandDirectories() = %q with warnings %q, want %q without warnings", files, output, want)
	}
}

func TestEachArgumentUsesItsOwnWorkspace(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"a/MODULE.bazel":  "",
		"a/.bazelignore":  "pkg/one\n",
		"a/pkg/one/BUILD": "",
		"a/pkg/two/BUILD": "",
		"b/REPO.bazel":    "ignore_directories([\"pkg/two\"])\n",
		"b/pkg/one/BUILD": "",
		"b/pkg/two/BUILD": "",
	})
	t.Chdir(filepath.Join(root, "a"))

	other := filepath.Join("..", "b", "pkg")
	files, err := ExpandDirectories([]string{"pkg", other}, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join("pkg", "two", "BUILD"), filepath.Join(other, "one", "BUILD")}
	if !reflect.DeepEqual(files, want) {
		t.Errorf("ExpandDirectories() = %q, want %q", files, want)
	}
}

func TestNestedWorkspacesUseEveryEnclosingWorkspace(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"MODULE.bazel":                    "",
		".bazelignore":                    "e2e/ignored\n",
		"e2e/ignored/MODULE.bazel":        "",
		"e2e/ignored/defs.bzl":            "",
		"e2e/smoke/MODULE.bazel":          "",
		"e2e/smoke/.bazelignore":          "out\n",
		"e2e/smoke/out/BUILD":             "",
		"e2e/smoke/vendor/BUILD":          "",
		"e2e/smoke/generated/BUILD":       "",
		"e2e/smoke/pkg/BUILD":             "",
		"e2e/smoke/pkg/out/BUILD":         "",
		"e2e/smoke/pkg/e2e/smoke/x/BUILD": "",
	})
	// One pattern is relative to the outer workspace, the other to the nested one.
	patterns := []string{"e2e/smoke/vendor", "generated"}
	smoke := filepath.Join("e2e", "smoke")
	for _, tc := range []struct {
		wd   string
		arg  string
		want []string
	}{
		{".", ".", []string{
			"MODULE.bazel",
			filepath.Join(smoke, "MODULE.bazel"),
			filepath.Join(smoke, "pkg", "BUILD"),
			filepath.Join(smoke, "pkg", "e2e", "smoke", "x", "BUILD"),
			filepath.Join(smoke, "pkg", "out", "BUILD"),
		}},
		{"e2e/smoke", ".", []string{
			"MODULE.bazel",
			filepath.Join("pkg", "BUILD"),
			filepath.Join("pkg", "e2e", "smoke", "x", "BUILD"),
			filepath.Join("pkg", "out", "BUILD"),
		}},
		{"e2e/ignored", ".", []string{}},
		{"e2e/ignored", "defs.bzl", []string{}},
		{"e2e/smoke", "vendor", []string{}},
		{"e2e/smoke/vendor", "BUILD", []string{}},
		{"e2e/smoke", "generated", []string{}},
		{"e2e/smoke/out", ".", []string{}},
	} {
		t.Run(tc.wd+"/"+tc.arg, func(t *testing.T) {
			t.Chdir(filepath.Join(root, filepath.FromSlash(tc.wd)))
			files, err := ExpandDirectories([]string{filepath.FromSlash(tc.arg)}, patterns, true)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(files, tc.want) {
				t.Errorf("ExpandDirectories() = %q, want %q", files, tc.want)
			}
		})
	}
}

func TestExcludesWithoutWorkspaceMarkers(t *testing.T) {
	root := t.TempDir()
	skipInsideWorkspace(t, root)
	writeFiles(t, root, map[string]string{
		"pkg/skip/BUILD": "",
		"pkg/keep/BUILD": "",
	})
	t.Chdir(root)
	files, err := ExpandDirectories([]string{"pkg"}, []string{"pkg/skip"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{filepath.Join("pkg", "keep", "BUILD")}; !reflect.DeepEqual(files, want) {
		t.Errorf("ExpandDirectories() = %q, want %q", files, want)
	}
}

func TestReadIgnoreDirectoriesLiteralSequences(t *testing.T) {
	for _, arg := range []string{`["vendor", "generated"]`, `("vendor", "generated")`} {
		root := t.TempDir()
		writeFiles(t, root, map[string]string{"REPO.bazel": "ignore_directories(" + arg + ")\n"})
		got, err := readIgnoreDirectories(filepath.Join(root, "REPO.bazel"))
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"vendor", "generated"}; !reflect.DeepEqual(got, want) {
			t.Errorf("ignore_directories(%s) = %q, want %q", arg, got, want)
		}
	}
}

func TestReadIgnoreDirectoriesUnsupportedExpressions(t *testing.T) {
	for _, tc := range []struct {
		arg  string
		expr string
	}{
		{`["vendor"] + ["generated"]`, `["vendor"] + ["generated"]`},
		{`dirs`, `dirs`},
		{`["vendor", dirs[0]]`, `dirs[0]`},
	} {
		root := t.TempDir()
		filename := filepath.Join(root, "REPO.bazel")
		writeFiles(t, root, map[string]string{"REPO.bazel": "dirs = [\"generated\"]\nignore_directories(" + tc.arg + ")\n"})
		got, err := readIgnoreDirectories(filename)
		if got != nil || err == nil || !strings.Contains(err.Error(), filename+":2:") || !strings.Contains(err.Error(), "cannot evaluate "+tc.expr) {
			t.Errorf("ignore_directories(%s) returned %q, %v; want an error locating %q", tc.arg, got, err, tc.expr)
		}
	}
}
