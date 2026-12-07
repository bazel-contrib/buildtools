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

// Package discovery finds Starlark files for buildifier's recursive mode.
package discovery

import (
	"os"
	"path"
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

// ExpandDirectories expands directory arguments to Starlark files. Exclusions
// are relative to the workspace containing each argument.
func ExpandDirectories(args []string, patterns []string, respectIgnores bool) ([]string, error) {
	files := []string{}
	excluders := make(map[string]*Excluder)
	for _, arg := range args {
		info, err := os.Lstat(arg)
		if err != nil {
			return []string{}, err
		}

		var excluder *Excluder
		var rel string
		if len(patterns) > 0 || respectIgnores {
			root, relativeArg, err := workspacePath(arg, info.IsDir())
			if err != nil {
				return []string{}, err
			}
			rel = relativeArg
			excluder = excluders[root]
			if excluder == nil {
				excluder, err = newExcluder(root, patterns, respectIgnores)
				if err != nil {
					return []string{}, err
				}
				excluders[root] = excluder
			}
			if excluder.Excluded(rel, info.IsDir()) {
				continue
			}
		}

		if info.Mode()&os.ModeSymlink != 0 {
			target, err := os.Stat(arg)
			if err != nil {
				return []string{}, err
			}
			if target.IsDir() {
				continue
			}
		}
		if !info.IsDir() {
			files = append(files, arg)
			continue
		}
		if info.Name() == ".git" {
			continue
		}
		if err := walk(arg, rel, excluder, &files); err != nil {
			return []string{}, err
		}
	}
	return files, nil
}

// workspacePath returns the workspace root and the slash-separated path of the
// argument relative to it. Outside a workspace, use the working directory if
// it contains the argument, or the argument's own directory otherwise.
func workspacePath(arg string, isDir bool) (string, string, error) {
	abs, err := filepath.Abs(arg)
	if err != nil {
		return "", "", err
	}
	dir := abs
	if !isDir {
		dir = filepath.Dir(abs)
	}
	root, _ := wspace.FindWorkspaceRoot(dir)
	if root == "" && isDir {
		// An inaccessible directory can prevent the marker search from
		// reaching its parents. A parent may still identify its workspace.
		root, _ = wspace.FindWorkspaceRoot(filepath.Dir(dir))
	}
	if root == "" {
		wd, err := os.Getwd()
		if err != nil {
			return "", "", err
		}
		if rel, err := filepath.Rel(wd, abs); err == nil && filepath.IsLocal(rel) {
			return wd, filepath.ToSlash(rel), nil
		}
		root = dir
	}
	rel, err := filepath.Rel(root, abs)
	return root, filepath.ToSlash(rel), err
}

// walk carries the argument's filesystem spelling for returned filenames and
// a workspace-relative path for exclusion matching.
func walk(dir, rel string, excluder *Excluder, files *[]string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		var childRel string
		if excluder != nil {
			childRel = path.Join(rel, name)
			if excluder.matches(childRel, entry.IsDir()) {
				continue
			}
		}
		filename := filepath.Join(dir, name)
		if entry.IsDir() {
			if name == ".git" {
				continue
			}
			if err := walk(filename, childRel, excluder, files); err != nil {
				return err
			}
		} else if isStarlarkFile(name) {
			// Skip dangling links and links to directories such as bazel-foo.bzl.
			if entry.Type()&os.ModeSymlink != 0 {
				stat, err := os.Stat(filename)
				if err != nil || stat.IsDir() {
					continue
				}
			}
			*files = append(*files, filename)
		}
	}
	return nil
}
