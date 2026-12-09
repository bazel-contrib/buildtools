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
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/bazel-contrib/buildtools/v10/build"
)

// IgnoreRules describes the directories of a repository that Bazel ignores, as
// configured by the .bazelignore file and the ignore_directories() function in
// the REPO.bazel file.
// TODO(#1530): Allow callers to add their own glob patterns, such as from
// buildifier's -exclude flag. Use checkGlob to validate them, but report
// invalid user patterns as errors rather than as warnings.
type IgnoreRules struct {
	// prefixes are repository-relative paths from .bazelignore.
	prefixes []string
	// globs are repository-relative glob patterns from REPO.bazel.
	globs []string
	// warnings describe arguments to ignore_directories() that are not
	// applied because they are not string literals. Rather than evaluating
	// Starlark, the tools report them so that users know the directories
	// they list are not skipped.
	warnings []string
}

// LoadIgnoreRules reads the ignore rules for the repository rooted at root.
// Missing files contribute no rules, but files that exist and cannot be read
// or parsed are reported as errors, since Bazel would fail on them as well.
// Errors from both files are reported together.
func LoadIgnoreRules(root string) (*IgnoreRules, error) {
	prefixes, bazelignoreErr := readBazelignore(filepath.Join(root, ".bazelignore"))
	globs, warnings, repoErr := readIgnoreDirectories(filepath.Join(root, "REPO.bazel"))
	if err := errors.Join(bazelignoreErr, repoErr); err != nil {
		return nil, err
	}
	return &IgnoreRules{prefixes: prefixes, globs: globs, warnings: warnings}, nil
}

// Warnings returns messages about ignore_directories() arguments in REPO.bazel
// that were skipped because they are not string literals. Bazel evaluates such
// expressions, so the skipped directories may not be ignored as expected.
func (r *IgnoreRules) Warnings() []string {
	if r == nil {
		return nil
	}
	return r.warnings
}

// readBazelignore returns the list of ignored prefixes from a .bazelignore file.
// It returns an empty list if the file does not exist.
func readBazelignore(filename string) ([]string, error) {
	ignoredPaths := []string{}

	data, err := os.ReadFile(filename)
	if errors.Is(err, fs.ErrNotExist) {
		return ignoredPaths, nil
	} else if err != nil {
		return nil, err
	}

	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines, comments, and absolute paths
		// Bazel will error out if there are any absolute paths in the .bazelignore file.
		if line == "" || strings.HasPrefix(line, "#") || path.IsAbs(line) {
			continue
		}

		ignoredPaths = append(ignoredPaths, path.Clean(line))
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading %s: %w", filename, err)
	}

	return ignoredPaths, nil
}

// readIgnoreDirectories returns the string literals passed to the
// ignore_directories() function in a REPO.bazel file, along with warnings for
// any arguments that are not string literals. It returns an empty list if the
// file does not exist.
func readIgnoreDirectories(filename string) ([]string, []string, error) {
	globs := []string{}
	var warnings []string

	data, err := os.ReadFile(filename)
	if errors.Is(err, fs.ErrNotExist) {
		return globs, nil, nil
	} else if err != nil {
		return nil, nil, err
	}
	f, err := build.ParseRepo(filename, data)
	if err != nil {
		return nil, nil, err
	}

	warn := func(expr build.Expr, format string, args ...interface{}) {
		start, _ := expr.Span()
		warnings = append(warnings, fmt.Sprintf("%s:%d:%d: %s", filename, start.Line, start.LineRune, fmt.Sprintf(format, args...)))
	}

	for _, stmt := range f.Stmt {
		call, ok := stmt.(*build.CallExpr)
		if !ok {
			continue
		}
		if ident, ok := call.X.(*build.Ident); !ok || ident.Name != "ignore_directories" {
			continue
		}
		for _, arg := range call.List {
			if assign, ok := arg.(*build.AssignExpr); ok {
				if ident, ok := assign.LHS.(*build.Ident); !ok || ident.Name != "dirs" {
					warn(arg, "unknown argument to ignore_directories() is not supported; directories it lists will not be skipped")
					continue
				}
				arg = assign.RHS
			}
			list, ok := arg.(*build.ListExpr)
			if !ok {
				warn(arg, "ignore_directories() argument is not a list literal and cannot be evaluated; directories it lists will not be skipped")
				continue
			}
			for _, elem := range list.List {
				str, ok := elem.(*build.StringExpr)
				if !ok {
					warn(elem, "ignore_directories() entry is not a string literal and cannot be evaluated; directories it matches will not be skipped")
				} else if msg := checkGlob(str.Value); msg != "" {
					warn(elem, "invalid ignore_directories() pattern %q: %s; directories it matches will not be skipped", str.Value, msg)
				} else {
					globs = append(globs, str.Value)
				}
			}
		}
	}
	return globs, warnings, nil
}

// checkGlob returns a description of the problem with the glob pattern, or ""
// if it is valid. Like Bazel's glob(), it rejects patterns that are empty or
// absolute, that have empty, "." or ".." segments, or that use "**" within a
// segment, rather than cleaning them.
func checkGlob(pattern string) string {
	if pattern == "" {
		return "pattern cannot be empty"
	}
	if strings.HasPrefix(pattern, "/") {
		return "pattern cannot be absolute"
	}
	for _, segment := range strings.Split(pattern, "/") {
		switch {
		case segment == "":
			return "empty segment not permitted"
		case segment == "." || segment == "..":
			return fmt.Sprintf("segment %q not permitted", segment)
		case segment != "**" && strings.Contains(segment, "**"):
			return "recursive wildcard must be its own segment"
		}
	}
	return ""
}

// IsIgnored returns true if the slash-separated, repository-relative path rel
// is ignored, either directly or because one of its parent directories is.
func (r *IgnoreRules) IsIgnored(rel string) bool {
	if r == nil || rel == "" || rel == "." {
		return false
	}

	for _, prefix := range r.prefixes {
		// Check if the path exactly matches the prefix or if it's a subdirectory of the prefix.
		if rel == prefix || strings.HasPrefix(rel, prefix+"/") {
			return true
		}
	}

	if len(r.globs) == 0 {
		return false
	}
	segments := strings.Split(rel, "/")
	for _, glob := range r.globs {
		// A directory is ignored if it or any of its parents matches.
		if matchesPrefix(strings.Split(glob, "/"), segments) {
			return true
		}
	}
	return false
}

// IsIgnoredPath returns true if the path p, located inside the repository
// rooted at root, is ignored.
func (r *IgnoreRules) IsIgnoredPath(root, p string) bool {
	if r == nil {
		return false
	}
	rel, err := filepath.Rel(root, p)
	if err != nil {
		return false
	}
	return r.IsIgnored(filepath.ToSlash(rel))
}

// matchesPrefix reports whether glob pattern segments match a non-empty
// leading part of the path segments, following the semantics of Bazel's glob():
// "**" matches zero or more segments, and other pattern segments may contain "*"
// and "?" wildcards; all other characters match themselves. Results are memoized so that patterns with several "**"
// segments take time proportional to len(patterns) * len(segments).
func matchesPrefix(patterns, segments []string) bool {
	const (
		unknown = iota
		matched
		unmatched
	)
	memo := make([]byte, (len(patterns)+1)*(len(segments)+1))

	var match func(pi, si int) bool
	match = func(pi, si int) bool {
		if pi == len(patterns) {
			// The pattern matched segments[:si]. This may be empty only if the
			// pattern consists of "**" segments, which match any path anyway.
			return true
		}
		state := &memo[pi*(len(segments)+1)+si]
		if *state != unknown {
			return *state == matched
		}
		var ok bool
		switch {
		case patterns[pi] == "**":
			ok = match(pi+1, si) || (si < len(segments) && match(pi, si+1))
		case si < len(segments):
			ok = matchSegment(patterns[pi], segments[si]) && match(pi+1, si+1)
		}
		if ok {
			*state = matched
		} else {
			*state = unmatched
		}
		return ok
	}
	return match(0, 0)
}

// matchSegment reports whether name matches the pattern, in which "*" matches
// any sequence of characters and "?" matches any single character. Unlike
// path.Match, it gives no special meaning to "[" or "\", because Bazel's
// glob() doesn't either.
//
// Like Bazel's glob(), a name starting with "." only matches a pattern that
// also starts with ".", except that a bare "*" matches every name.
func matchSegment(pattern, name string) bool {
	if pattern == "*" {
		return true
	}
	if strings.HasPrefix(name, ".") && !strings.HasPrefix(pattern, ".") {
		return false
	}
	p, n := []rune(pattern), []rune(name)
	// After a "*", starP is the pattern position following it and starN is
	// the position in name up to which the "*" is assumed to match.
	starP, starN := -1, 0
	pi, ni := 0, 0
	for ni < len(n) {
		switch {
		case pi < len(p) && p[pi] == '*':
			pi++
			starP, starN = pi, ni
		case pi < len(p) && (p[pi] == '?' || p[pi] == n[ni]):
			pi++
			ni++
		case starP >= 0:
			// Let the last "*" match one more character and retry.
			starN++
			pi, ni = starP, starN
		default:
			return false
		}
	}
	for pi < len(p) && p[pi] == '*' {
		pi++
	}
	return pi == len(p)
}
