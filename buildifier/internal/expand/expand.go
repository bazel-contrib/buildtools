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

// Package expand finds the Starlark files that buildifier processes.
package expand

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bazel-contrib/buildtools/v10/wspace"
)

func isStarlarkFile(name string) bool {
	ext := filepath.Ext(name)
	switch ext {
	case ".bazel", ".BUILD", ".bzl", ".sky", ".star":
		return true
	}

	switch ext {
	case ".oss":
		return strings.HasPrefix(name, "BUILD.") || strings.HasPrefix(name, "WORKSPACE.")
	}

	return name == "BUILD" || name == "WORKSPACE" || name == "WORKSPACE.bzlmod"
}

func skip(info os.FileInfo) bool {
	return info.IsDir() && info.Name() == ".git"
}

// Directories takes a list of file/directory names and returns a list with file names
// by traversing each directory recursively and searching for relevant Starlark files.
// If respectIgnores is true, directories ignored by Bazel (via .bazelignore or
// ignore_directories() in REPO.bazel) are skipped, including directories passed
// explicitly. Files passed explicitly are always returned.
// TODO(#1530): Accept the user's -exclude patterns as well, applied whether or
// not respectIgnores is set.
func Directories(args []string, respectIgnores bool) ([]string, error) {
	files := []string{}
	ignoreRulesByRoot := make(map[string]*wspace.IgnoreRules)
	for _, arg := range args {
		info, err := os.Stat(arg)
		if err != nil {
			return []string{}, err
		}
		if !info.IsDir() {
			files = append(files, arg)
			continue
		}

		var root string
		var ignoreRules *wspace.IgnoreRules
		if respectIgnores {
			root, ignoreRules, err = findIgnoreRules(arg, ignoreRulesByRoot)
			if err != nil {
				return []string{}, err
			}
		}

		err = filepath.Walk(arg, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if skip(info) {
				return filepath.SkipDir
			}
			if info.IsDir() && ignoreRules != nil {
				abs, err := filepath.Abs(path)
				if err == nil && ignoreRules.IsIgnoredPath(root, abs) {
					if path == arg {
						fmt.Fprintf(os.Stderr, "buildifier: warning: skipping %s because it is ignored by Bazel\n", arg)
					}
					return filepath.SkipDir
				}
			}
			if !info.IsDir() && isStarlarkFile(info.Name()) {
				// Don't traverse into directory symlinks such as bazel-foo.bzl
				// for a project called foo.bzl.
				if info.Mode()&os.ModeSymlink != 0 {
					stat, err := os.Stat(path)
					if err != nil || stat.IsDir() {
						return nil
					}
				}
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			return []string{}, err
		}
	}
	return files, nil
}

// findIgnoreRules returns the absolute workspace root containing dir and its
// ignore rules, caching the rules per workspace root. Warnings about the rules
// are printed to stderr when they are first loaded. It returns nil rules if dir
// is not inside a workspace.
func findIgnoreRules(dir string, cache map[string]*wspace.IgnoreRules) (string, *wspace.IgnoreRules, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", nil, err
	}
	root, _ := wspace.FindWorkspaceRoot(abs)
	if root == "" {
		return "", nil, nil
	}
	rules, ok := cache[root]
	if !ok {
		if rules, err = wspace.LoadIgnoreRules(root); err != nil {
			return "", nil, err
		}
		for _, w := range rules.Warnings() {
			fmt.Fprintf(os.Stderr, "buildifier: warning: %s\n", w)
		}
		cache[root] = rules
	}
	return root, rules, nil
}
