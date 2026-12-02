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

// Buildozer is a tool for programmatically editing BUILD files.

package edit

import (
	"github.com/bazel-contrib/buildtools/v10/edit"
	"os"
	_ "unsafe"
)

// Options represents choices about how buildozer should behave.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/edit.Options instead.
//
//go:fix inline
type Options = edit.Options

// NewOpts returns a new Options struct with some defaults set.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/edit.NewOpts instead.
//
//go:fix inline
func NewOpts() *Options {
	return edit.NewOpts()
}

// Usage is a user-overridden func to print the program usage.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/edit.Usage instead.
//
//go:linkname Usage github.com/bazel-contrib/buildtools/v10/edit.Usage
var Usage func()

// CmdEnvironment stores the information the commands below have access to.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/edit.CmdEnvironment instead.
//
//go:fix inline
type CmdEnvironment = edit.CmdEnvironment

// AttrType is an enum representing a type of the attribute, e.g. expr or not
// provided type
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/edit.AttrType instead.
//
//go:fix inline
type AttrType = edit.AttrType

// CommandInfo provides a command function and info on incoming arguments.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/edit.CommandInfo instead.
//
//go:fix inline
type CommandInfo = edit.CommandInfo

// AllCommands associates the command names with their function and number
// of arguments.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/edit.AllCommands instead.
//
//go:linkname AllCommands github.com/bazel-contrib/buildtools/v10/edit.AllCommands
var AllCommands map[string]CommandInfo

// SplitOnSpaces behaves like strings.Fields, except that spaces can be escaped.
// Also splits on linebreaks unless they are escaped too.
// " some dummy\\ string" -> ["some", "dummy string"]
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/edit.SplitOnSpaces instead.
//
//go:fix inline
func SplitOnSpaces(input string) []string {
	return edit.SplitOnSpaces(input)
}

// BuildFileNames is exported so that users that want to override it
// in scripts are free to do so.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/edit.BuildFileNames instead.
//
//go:linkname BuildFileNames github.com/bazel-contrib/buildtools/v10/edit.BuildFileNames
var BuildFileNames [3]string

// Buildifier formats the build file using the buildifier logic.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/edit.Buildifier instead.
//
//go:fix inline
type Buildifier = edit.Buildifier

// RegisterBuildifier replaces the default buildifier with an
// alternative implementation.
//
// It may only be called once.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/edit.RegisterBuildifier instead.
//
//go:fix inline
func RegisterBuildifier(b Buildifier) {
	edit.RegisterBuildifier(b)
}

// EditFile is a function that does any prework needed before editing a file.
// e.g. "checking out for write" from a locking source control repo.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/edit.EditFile instead.
//
//go:linkname EditFile github.com/bazel-contrib/buildtools/v10/edit.EditFile
var EditFile func(fi os.FileInfo, name string) error

// Buildozer loops over all arguments on the command line fixing BUILD files.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/edit.Buildozer instead.
//
//go:fix inline
func Buildozer(opts *Options, args []string) int {
	return edit.Buildozer(opts, args)
}

// ExecuteCommandsOnInlineFile executes the given commands on the given file content.
// Returns the new file content after applying the commands.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/edit.ExecuteCommandsOnInlineFile instead.
//
//go:fix inline
func ExecuteCommandsOnInlineFile(fileContent []byte, commands []string) ([]byte, error) {
	return edit.ExecuteCommandsOnInlineFile(fileContent, commands)
}
