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
	"path/filepath"
	"strings"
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

// ExpandDirectories takes a list of file/directory names and returns a list with file names
// by traversing each directory recursively and searching for relevant Starlark files. Paths
// that match the configured exclusions are skipped.
func ExpandDirectories(args []string, patterns []string, respectIgnores bool) ([]string, error) {
	var excluder *Excluder
	if len(patterns) > 0 || respectIgnores {
		var err error
		excluder, err = NewExcluder(patterns, respectIgnores)
		if err != nil {
			return []string{}, err
		}
	}
	files := []string{}
	for _, arg := range args {
		info, err := os.Stat(arg)
		if err != nil {
			return []string{}, err
		}
		if !info.IsDir() {
			files = append(files, arg)
			continue
		}
		err = filepath.Walk(arg, func(filename string, info os.FileInfo, err error) error {
			// Check exclusions first, so that excluded paths never fail the run,
			// e.g. when they are unreadable.
			if excluder.Excluded(filename) {
				if err == nil && info.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if err != nil {
				return err
			}
			if skip(info) {
				return filepath.SkipDir
			}
			if !info.IsDir() && isStarlarkFile(info.Name()) {
				// Don't traverse into directory symlinks such as bazel-foo.bzl
				// for a project called foo.bzl.
				if info.Mode()&os.ModeSymlink != 0 {
					stat, err := os.Stat(filename)
					if err != nil || stat.IsDir() {
						return nil
					}
				}
				files = append(files, filename)
			}
			return nil
		})
		if err != nil {
			return []string{}, err
		}
	}
	return files, nil
}
