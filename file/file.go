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

// Package file provides utility file operations.
package file

import (
	_ "github.com/bazel-contrib/buildtools/v10/file"
	"io"
	"os"
	_ "unsafe"
)

// ReadFile can be updated from the caller to change the API
// for reading a file.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/file.ReadFile instead.
//
//go:linkname ReadFile github.com/bazel-contrib/buildtools/v10/file.ReadFile
var ReadFile func(name string) ([]byte, os.FileInfo, error)

// WriteFile can be updated from the caller to change the API
// for writing a file.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/file.WriteFile instead.
//
//go:linkname WriteFile github.com/bazel-contrib/buildtools/v10/file.WriteFile
var WriteFile func(name string, data []byte) error

// WriteFileMode can be updated from the caller to change the API
// for writing a file with a specific mode.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/file.WriteFileMode instead.
//
//go:linkname WriteFileMode github.com/bazel-contrib/buildtools/v10/file.WriteFileMode
var WriteFileMode func(name string, data []byte, mode os.FileMode) error

// OpenReadFile can be updated from the caller to change the API
// for opening a file.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/file.OpenReadFile instead.
//
//go:linkname OpenReadFile github.com/bazel-contrib/buildtools/v10/file.OpenReadFile
var OpenReadFile func(name string) io.ReadCloser

// DisableSymlinkSafety disables symlink safety checks for WriteFile and WriteFileMode.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/file.DisableSymlinkSafety instead.
//
//go:linkname DisableSymlinkSafety github.com/bazel-contrib/buildtools/v10/file.DisableSymlinkSafety
var DisableSymlinkSafety bool
