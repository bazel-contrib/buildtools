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

package utils

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestExpandDirectories(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir("examples", 0o755); err != nil {
		t.Fatal(err)
	}
	buildFile := filepath.Join("examples", "BUILD")
	for name, content := range map[string]string{
		"MODULE.bazel": "",
		".bazelignore": "examples\n",
		buildFile:      "",
		"explicit.txt": "",
	} {
		if err := os.WriteFile(name, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	args := []string{".", "explicit.txt"}
	got, err := ExpandDirectories(&args)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"MODULE.bazel", buildFile, "explicit.txt"}; !slices.Equal(got, want) {
		t.Errorf("ExpandDirectories() = %q, want %q", got, want)
	}
}
