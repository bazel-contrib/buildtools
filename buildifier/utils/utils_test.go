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

func TestExpandDirectoriesIncludesIgnoredDirectories(t *testing.T) {
	tmp := t.TempDir()
	for name, content := range map[string]string{
		"MODULE.bazel":  "",
		".bazelignore":  "ignored\n",
		"BUILD":         "",
		"ignored/BUILD": "",
	} {
		path := filepath.Join(tmp, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	// ExpandDirectories predates support for ignored directories and keeps
	// its original behavior of searching every directory.
	args := []string{tmp}
	files, err := ExpandDirectories(&args)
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
	want := []string{"BUILD", "MODULE.bazel", "ignored/BUILD"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ExpandDirectories(%q) = %q, want %q", args, got, want)
	}
}
