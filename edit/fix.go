/*
Copyright 2016 Google LLC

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

// Functions to clean and fix BUILD files

package edit

import (
	"github.com/bazel-contrib/buildtools/v10/edit"
	"github.com/bazelbuild/buildtools/build"
	_ "unsafe"
)

// AllRuleFixes is a list of all Buildozer fixes that can be applied on a rule.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/edit.AllRuleFixes instead.
//
//go:linkname AllRuleFixes github.com/bazel-contrib/buildtools/v10/edit.AllRuleFixes
var AllRuleFixes []struct {
	Name    string
	Fn      func(file *build.File, rule *build.Rule, pkg string) bool
	Message string
}

// FileLevelFixes is a list of all Buildozer fixes that apply on the whole file.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/edit.FileLevelFixes instead.
//
//go:linkname FileLevelFixes github.com/bazel-contrib/buildtools/v10/edit.FileLevelFixes
var FileLevelFixes []struct {
	Name    string
	Fn      func(file *build.File) bool
	Message string
}

// FixRule aims to fix errors in BUILD files, remove deprecated features, and
// simplify the code.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/edit.FixRule instead.
//
//go:fix inline
func FixRule(f *build.File, pkg string, rule *build.Rule, fixes []string) *build.File {
	return edit.FixRule(f, pkg, rule, fixes)
}

// FixFile fixes everything it can in the BUILD file.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/edit.FixFile instead.
//
//go:fix inline
func FixFile(f *build.File, pkg string, fixes []string) *build.File {
	return edit.FixFile(f, pkg, fixes)
}
