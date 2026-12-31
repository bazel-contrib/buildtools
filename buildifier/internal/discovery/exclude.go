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
	"bufio"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"unicode"

	"github.com/bazel-contrib/buildtools/v10/build"
)

// Excluder decides which paths are skipped during recursive file discovery.
//
// Patterns use the syntax of Bazel's glob(): '*' and '?' match within a single
// path segment, and '**' as a whole segment matches any number of segments.
// A name starting with '.' only matches a segment that also starts with '.',
// or a bare '*' or '**'.
// Patterns are relative to the workspace root, so that they mean the same
// thing wherever buildifier runs and wherever they are configured, e.g. in
// .buildifier.json. A pattern matching a directory excludes all of its
// contents. Only explicit -exclude patterns can exclude individual files, and
// those ending in a slash match directories only.
type Excluder struct {
	patterns []excludePattern
}

type excludePattern struct {
	segments []string
	dirsOnly bool
}

func newExcluder(root string, patterns []string, respectIgnores bool) (*Excluder, error) {
	e := &Excluder{}
	for _, pattern := range patterns {
		if err := e.add(bazelGlobEscaper.Replace(pattern), false); err != nil {
			return nil, fmt.Errorf("invalid exclude pattern %q: %w", pattern, err)
		}
	}
	if !respectIgnores {
		return e, nil
	}
	bazelignore := filepath.Join(root, ".bazelignore")
	ignored, err := readBazelignore(bazelignore, runtime.GOOS == "windows")
	if err != nil {
		return nil, err
	}
	for _, dir := range ignored {
		if err := e.add(literalPathEscaper.Replace(dir), true); err != nil {
			return nil, fmt.Errorf("%s: invalid entry %q: %w", bazelignore, dir, err)
		}
	}
	repoFile := filepath.Join(root, "REPO.bazel")
	ignored, err = readIgnoreDirectories(repoFile)
	if err != nil {
		return nil, err
	}
	for _, pattern := range ignored {
		if err := e.add(bazelGlobEscaper.Replace(pattern), true); err != nil {
			return nil, fmt.Errorf("%s: invalid ignore_directories() pattern %q: %w", repoFile, pattern, err)
		}
	}
	return e, nil
}

// ValidatePattern reports whether an explicit -exclude pattern is malformed.
func ValidatePattern(pattern string) error {
	if _, err := parsePattern(bazelGlobEscaper.Replace(pattern), false); err != nil {
		return fmt.Errorf("invalid exclude pattern %q: %w", pattern, err)
	}
	return nil
}

func (e *Excluder) add(pattern string, dirsOnly bool) error {
	parsed, err := parsePattern(pattern, dirsOnly)
	if err != nil {
		return err
	}
	e.patterns = append(e.patterns, parsed)
	return nil
}

func parsePattern(pattern string, dirsOnly bool) (excludePattern, error) {
	if pattern == "" {
		return excludePattern{}, errors.New("empty pattern")
	}
	if strings.HasPrefix(pattern, "/") {
		return excludePattern{}, errors.New("patterns are relative to the workspace root")
	}
	if trimmed, ok := strings.CutSuffix(pattern, "/"); ok {
		pattern, dirsOnly = trimmed, true
	}
	segments := strings.Split(pattern, "/")
	for _, segment := range segments {
		switch {
		case segment == "" || segment == "." || segment == "..":
			return excludePattern{}, fmt.Errorf("invalid path segment %q", segment)
		case segment != "**" && strings.Contains(segment, "**"):
			return excludePattern{}, errors.New("'**' must be a whole path segment")
		}
	}
	return excludePattern{segments: segments, dirsOnly: dirsOnly}, nil
}

// Excluded reports whether the entry or any of its ancestor directories matches
// an exclusion. rel is a slash-separated path relative to the workspace root,
// or "." for the root itself.
func (e *Excluder) Excluded(rel string, isDir bool) bool {
	for ; rel != "."; rel = path.Dir(rel) {
		if e.matches(rel, isDir) {
			return true
		}
		isDir = true
	}
	return false
}

// matches checks only the given entry. The walker can skip checking ancestors
// because it prunes matching directories before visiting their children.
func (e *Excluder) matches(rel string, isDir bool) bool {
	segments := strings.Split(rel, "/")
	for _, pattern := range e.patterns {
		if (!pattern.dirsOnly || isDir) && matchSegments(pattern.segments, segments) {
			return true
		}
	}
	return false
}

func matchSegments(pattern, segments []string) bool {
	var patternPos, pathPos int
	// First let ** match nothing. If a later segment mismatches, let the
	// most recent ** consume one more segment and retry its suffix.
	afterGlobstar, globstarEnd := -1, 0
	for pathPos < len(segments) {
		if patternPos < len(pattern) {
			if pattern[patternPos] == "**" {
				patternPos++
				afterGlobstar, globstarEnd = patternPos, pathPos
				continue
			}
			if matchSegment(pattern[patternPos], segments[pathPos]) {
				patternPos++
				pathPos++
				continue
			}
		}
		if afterGlobstar == -1 {
			return false
		}
		globstarEnd++
		patternPos, pathPos = afterGlobstar, globstarEnd
	}
	for patternPos < len(pattern) && pattern[patternPos] == "**" {
		patternPos++
	}
	return patternPos == len(pattern)
}

// matchSegment matches one path segment. As in Bazel's glob(), a leading dot
// in the name must be matched explicitly, except by a bare "*".
func matchSegment(pattern, name string) bool {
	if pattern == "*" {
		return true
	}
	if strings.HasPrefix(name, ".") && !strings.HasPrefix(pattern, ".") {
		return false
	}
	matched, _ := path.Match(pattern, name)
	return matched
}

// path.Match also interprets character classes and backslash escapes. Bazel
// patterns only use * and ?, while .bazelignore paths are entirely literal.
var (
	bazelGlobEscaper   = strings.NewReplacer(`\`, `\\`, "[", `\[`)
	literalPathEscaper = strings.NewReplacer(`\`, `\\`, "[", `\[`, "*", `\*`, "?", `\?`)
)

// readBazelignore returns the paths listed in a .bazelignore file, if any.
func readBazelignore(filename string, windows bool) ([]string, error) {
	file, err := os.Open(filename)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var dirs []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		dir, err := cleanIgnoredPath(line, windows)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", filename, err)
		}
		if dir != "" {
			dirs = append(dirs, dir)
		}
	}
	return dirs, scanner.Err()
}

// cleanIgnoredPath normalizes a .bazelignore entry. Like Bazel, it rejects
// absolute paths and skips entries that lead out of the workspace, for which
// it returns an empty path. On Windows,
// Bazel also accepts backslashes as separators and rejects names that are
// invalid there.
func cleanIgnoredPath(line string, windows bool) (string, error) {
	dir := line
	if windows {
		dir = strings.ReplaceAll(dir, `\`, "/")
	}
	if strings.HasPrefix(dir, "/") || windows && windowsDrive.MatchString(dir) {
		return "", fmt.Errorf("%q cannot be an absolute path", line)
	}
	if windows {
		if err := checkWindowsPath(line, dir); err != nil {
			return "", err
		}
	}
	dir = path.Clean(dir)
	if dir == "." || dir == ".." || strings.HasPrefix(dir, "../") {
		return "", nil
	}
	return dir, nil
}

var windowsDrive = regexp.MustCompile(`^[A-Za-z]:/`)

// checkWindowsPath rejects the slash-separated relative path dir, read from
// line, if Bazel cannot parse it as a path on Windows.
func checkWindowsPath(line, dir string) error {
	// A drive may prefix a relative path, as in C:foo.
	if len(dir) >= 2 && dir[1] == ':' && unicode.IsLetter(rune(dir[0])) {
		dir = dir[2:]
	}
	for _, segment := range strings.Split(dir, "/") {
		for _, c := range segment {
			if c < ' ' || strings.ContainsRune(`<>:"|?*`, c) {
				return fmt.Errorf("%q contains %q, which is invalid in a Windows path", line, c)
			}
		}
		if strings.HasSuffix(segment, " ") {
			return fmt.Errorf("%q has a path segment ending in a space", line)
		}
	}
	return nil
}

// readIgnoreDirectories returns the patterns passed to ignore_directories() in
// a REPO.bazel file, if any.
func readIgnoreDirectories(filename string) ([]string, error) {
	data, err := os.ReadFile(filename)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	f, err := build.ParseRepo(filename, data)
	if err != nil {
		return nil, err
	}

	var patterns []string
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
				arg = assign.RHS
			}
			var items []build.Expr
			switch seq := arg.(type) {
			case *build.ListExpr:
				items = seq.List
			case *build.TupleExpr:
				items = seq.List
			default:
				return nil, unsupportedIgnoreExpression(filename, arg)
			}
			for _, item := range items {
				str, ok := item.(*build.StringExpr)
				if !ok {
					return nil, unsupportedIgnoreExpression(filename, item)
				}
				patterns = append(patterns, str.Value)
			}
		}
	}
	return patterns, nil
}

func unsupportedIgnoreExpression(filename string, expr build.Expr) error {
	pos, _ := expr.Span()
	return fmt.Errorf("%s:%d:%d: buildifier requires a literal list or tuple of strings for ignore_directories(), cannot evaluate %s", filename, pos.Line, pos.LineRune, build.FormatString(expr))
}
