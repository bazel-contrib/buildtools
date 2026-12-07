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
	"fmt"
	"io"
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
// are relative to the workspaces containing each argument.
func ExpandDirectories(args []string, patterns []string, respectIgnores bool) ([]string, error) {
	files := []string{}
	d := &discoverer{patterns: patterns, respectIgnores: respectIgnores, excluders: make(map[string]*Excluder)}
	for _, arg := range args {
		info, err := os.Lstat(arg)
		if err != nil {
			return []string{}, err
		}

		var scopes []scope
		if len(patterns) > 0 || respectIgnores {
			scopes, err = d.workspaceScopes(arg, info.IsDir())
			if err != nil {
				return []string{}, err
			}
			if excluded(scopes, info.IsDir()) {
				fmt.Fprintf(warnings, "buildifier: warning: skipping excluded path %s\n", arg)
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
		if err := d.walk(arg, scopes, &files); err != nil {
			return []string{}, err
		}
	}
	return files, nil
}

// warnings receives a message for each argument that is skipped.
var warnings io.Writer = os.Stderr

// discoverer caches the exclusions of each workspace it meets.
type discoverer struct {
	patterns       []string
	respectIgnores bool
	excluders      map[string]*Excluder
}

// scope is a path as seen from one of the workspaces that contain it: the
// workspace's exclusions and the slash-separated path relative to its root.
type scope struct {
	excluder *Excluder
	rel      string
}

func excluded(scopes []scope, isDir bool) bool {
	for _, s := range scopes {
		if s.excluder.Excluded(s.rel, isDir) {
			return true
		}
	}
	return false
}

func (d *discoverer) excluder(root string) (*Excluder, error) {
	if e := d.excluders[root]; e != nil {
		return e, nil
	}
	e, err := newExcluder(root, d.patterns, d.respectIgnores)
	if err != nil {
		return nil, err
	}
	d.excluders[root] = e
	return e, nil
}

// workspaceScopes returns a scope for every workspace containing the argument,
// so that a nested workspace is also subject to the exclusions of the
// workspaces around it. Outside a workspace, the root is the working directory
// if it contains the argument, or the argument's own directory otherwise.
func (d *discoverer) workspaceScopes(arg string, isDir bool) ([]scope, error) {
	abs, err := filepath.Abs(arg)
	if err != nil {
		return nil, err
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
	var roots []string
	for root != "" {
		roots = append(roots, root)
		parent := filepath.Dir(root)
		if parent == root {
			break
		}
		root, _ = wspace.FindWorkspaceRoot(parent)
	}
	if len(roots) == 0 {
		wd, err := os.Getwd()
		if err != nil {
			return nil, err
		}
		if rel, err := filepath.Rel(wd, abs); err == nil && filepath.IsLocal(rel) {
			roots = []string{wd}
		} else {
			roots = []string{dir}
		}
	}

	scopes := make([]scope, 0, len(roots))
	for _, root := range roots {
		rel, err := filepath.Rel(root, abs)
		if err != nil {
			return nil, err
		}
		excluder, err := d.excluder(root)
		if err != nil {
			return nil, err
		}
		scopes = append(scopes, scope{excluder, filepath.ToSlash(rel)})
	}
	return scopes, nil
}

// workspaceMarkers are the names wspace.FindWorkspaceRoot looks for.
var workspaceMarkers = map[string]bool{
	"WORKSPACE":       true,
	"WORKSPACE.bazel": true,
	"MODULE.bazel":    true,
	"REPO.bazel":      true,
	".buckconfig":     true,
	"pants":           true,
}

// nestedScope returns the scope of dir's own workspace if dir is the root of
// one that scopes doesn't cover yet.
func (d *discoverer) nestedScope(dir string, entries []os.DirEntry, scopes []scope) (*scope, error) {
	for _, s := range scopes {
		if s.rel == "." {
			return nil, nil
		}
	}
	marked := false
	for _, entry := range entries {
		marked = marked || workspaceMarkers[entry.Name()]
	}
	if !marked {
		return nil, nil
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if root, _ := wspace.FindWorkspaceRoot(abs); root != abs {
		return nil, nil
	}
	excluder, err := d.excluder(abs)
	if err != nil {
		return nil, err
	}
	return &scope{excluder, "."}, nil
}

// walk carries the argument's filesystem spelling for returned filenames and
// workspace-relative paths for exclusion matching. Without exclusions, scopes
// is empty.
func (d *discoverer) walk(dir string, scopes []scope, files *[]string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	if len(scopes) > 0 {
		nested, err := d.nestedScope(dir, entries, scopes)
		if err != nil {
			return err
		}
		if nested != nil {
			scopes = append(scopes[:len(scopes):len(scopes)], *nested)
		}
	}
entries:
	for _, entry := range entries {
		name := entry.Name()
		childScopes := make([]scope, len(scopes))
		for i, s := range scopes {
			// The walker prunes matching directories before visiting their
			// children, so only the entry itself needs checking.
			childScopes[i] = scope{s.excluder, path.Join(s.rel, name)}
			if s.excluder.matches(childScopes[i].rel, entry.IsDir()) {
				continue entries
			}
		}
		filename := filepath.Join(dir, name)
		if entry.IsDir() {
			if name == ".git" {
				continue
			}
			if err := d.walk(filename, childScopes, files); err != nil {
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
