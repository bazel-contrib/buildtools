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

// Package warn implements functions that generate warnings for BUILD files.
package warn

import (
	"github.com/bazel-contrib/buildtools/v10/warn"
	"github.com/bazelbuild/buildtools/build"
	_ "unsafe"
)

// LintMode is an enum representing a linter mode. Can be either "warn", "fix", or "suggest"
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/warn.LintMode instead.
//
//go:fix inline
type LintMode = warn.LintMode

// Deprecated: Use the identically named constants in github.com/bazel-contrib/buildtools/v10/warn instead.
//
//go:fix inline
const (
	// ModeWarn means only warnings should be returned for each finding.
	ModeWarn = warn.ModeWarn

	// ModeFix means that all warnings that can be fixed automatically should be fixed and
	// no warnings should be returned for them.
	ModeFix = warn.ModeFix

	// ModeSuggest means that automatic fixes shouldn't be applied, but instead corresponding
	// suggestions should be attached to all warnings that can be fixed automatically.
	ModeSuggest = warn.ModeSuggest
)

// LinterFinding is a low-level warning reported by single linter/fixer functions.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/warn.LinterFinding instead.
//
//go:fix inline
type LinterFinding = warn.LinterFinding

// LinterReplacement is a low-level object returned by single fixer functions.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/warn.LinterReplacement instead.
//
//go:fix inline
type LinterReplacement = warn.LinterReplacement

// A Finding is a warning reported by the analyzer. It may contain an optional suggested fix.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/warn.Finding instead.
//
//go:fix inline
type Finding = warn.Finding

// A Replacement is a suggested fix. Text between Start and End should be replaced with Content.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/warn.Replacement instead.
//
//go:fix inline
type Replacement = warn.Replacement

// RuleWarningMap lists the warnings that run on a single rule.
// These warnings run only on BUILD files (not bzl files).
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/warn.RuleWarningMap instead.
//
//go:linkname RuleWarningMap github.com/bazel-contrib/buildtools/v10/warn.RuleWarningMap
var RuleWarningMap map[string]func(call *build.CallExpr, pkg string) *LinterFinding

// FileWarningMap lists the warnings that run on the whole file.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/warn.FileWarningMap instead.
//
//go:linkname FileWarningMap github.com/bazel-contrib/buildtools/v10/warn.FileWarningMap
var FileWarningMap map[string]func(f *build.File) []*LinterFinding

// MultiFileWarningMap lists the warnings that run on the whole file, but may use other files.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/warn.MultiFileWarningMap instead.
//
//go:linkname MultiFileWarningMap github.com/bazel-contrib/buildtools/v10/warn.MultiFileWarningMap
var MultiFileWarningMap map[string]func(f *build.File, fileReader *FileReader) []*LinterFinding

// HasDisablingComment checks if a node has a comment that disables a certain warning
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/warn.HasDisablingComment instead.
//
//go:fix inline
func HasDisablingComment(expr build.Expr, warning string) bool {
	return warn.HasDisablingComment(expr, warning)
}

// DisabledWarning checks if the warning was disabled by a comment.
// The comment format is buildozer: disable=<warning>
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/warn.DisabledWarning instead.
//
//go:fix inline
func DisabledWarning(f *build.File, findingLine int, warning string) bool {
	return warn.DisabledWarning(f, findingLine, warning)
}

// FileWarnings returns a list of all warnings found in the file.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/warn.FileWarnings instead.
//
//go:fix inline
func FileWarnings(f *build.File, enabledWarnings []string, formatted *[]byte, mode LintMode, fileReader *FileReader) []*Finding {
	return warn.FileWarnings(f, enabledWarnings, formatted, mode, fileReader)
}

// FixWarnings fixes all warnings that can be fixed automatically.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/warn.FixWarnings instead.
//
//go:fix inline
func FixWarnings(f *build.File, enabledWarnings []string, verbose bool, fileReader *FileReader) {
	warn.FixWarnings(f, enabledWarnings, verbose, fileReader)
}

// AllWarnings is the list of all available warnings.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/warn.AllWarnings instead.
//
//go:linkname AllWarnings github.com/bazel-contrib/buildtools/v10/warn.AllWarnings
var AllWarnings []string

// DefaultWarnings is the list of all warnings that should be used inside google3
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/warn.DefaultWarnings instead.
//
//go:linkname DefaultWarnings github.com/bazel-contrib/buildtools/v10/warn.DefaultWarnings
var DefaultWarnings []string
