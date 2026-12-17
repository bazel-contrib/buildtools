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

package discovery

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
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

func TestExpandDirectoriesSymlinks(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"pkg/BUILD": ""})
	t.Chdir(root)
	for _, link := range []struct{ name, target string }{
		{"dir.bzl", "pkg"},
		{"file.bzl", filepath.Join("pkg", "BUILD")},
		{"dangling.bzl", "missing"},
	} {
		if err := os.Symlink(link.target, link.name); err != nil {
			if runtime.GOOS == "windows" {
				t.Skipf("cannot create a symlink: %v", err)
			}
			t.Fatal(err)
		}
	}
	files, err := ExpandDirectories([]string{".", "dir.bzl", "file.bzl"}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"file.bzl", filepath.Join("pkg", "BUILD"), "file.bzl"}
	if !reflect.DeepEqual(files, want) {
		t.Errorf("ExpandDirectories() = %q, want %q", files, want)
	}

	// The pattern below is relative to root only outside a workspace.
	skipInsideWorkspace(t, root)
	args := []string{"dangling.bzl", "file.bzl"}
	files, err = ExpandDirectories(args, []string{"dangling.bzl"}, false)
	if err != nil || !reflect.DeepEqual(files, []string{"file.bzl"}) {
		t.Errorf("ExpandDirectories with excluded link = %q, %v; want [file.bzl], nil", files, err)
	}
	if _, err := ExpandDirectories(args, []string{"other.bzl"}, false); !os.IsNotExist(err) {
		t.Errorf("ExpandDirectories with included link returned %v, want a missing target error", err)
	}
}

func TestUnreadableDirectoryArgument(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires Unix directory permissions")
	}
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"MODULE.bazel": "", "pkg/keep.bzl": "", "vendor/BUILD": ""})
	vendor := filepath.Join(root, "vendor")
	if err := os.Chmod(vendor, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(vendor, 0o755) })
	if _, err := os.ReadDir(vendor); !os.IsPermission(err) {
		t.Skip("directory permissions are not enforced for the current user")
	}

	for _, tc := range []struct{ name, cwd, arg string }{
		{"sibling", filepath.Join(root, "pkg"), filepath.Join("..", "vendor")},
		{"absolute", t.TempDir(), vendor},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(tc.cwd)
			files, err := ExpandDirectories([]string{tc.arg}, []string{"vendor"}, false)
			if err != nil || len(files) != 0 {
				t.Errorf("ExpandDirectories with excluded directory = %q, %v; want no files, nil", files, err)
			}
			if _, err := ExpandDirectories([]string{tc.arg}, []string{"somewhere_else"}, false); !os.IsPermission(err) {
				t.Errorf("ExpandDirectories with included directory returned %v, want a permission error", err)
			}
		})
	}
}
