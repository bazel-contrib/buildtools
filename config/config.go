/*
Copyright 2017 Google LLC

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

// Package config provides environment specific configuration elements to unused_deps
package config

import (
	_ "github.com/bazel-contrib/buildtools/v10/config"
	_ "unsafe"
)

// Deprecated: Use the identically named variables in github.com/bazel-contrib/buildtools/v10/config instead.
var (
	// DefaultBuildTool should be used to build and extract deps
	//
	//go:linkname DefaultBuildTool github.com/bazel-contrib/buildtools/v10/config.DefaultBuildTool
	DefaultBuildTool string

	// BuildToolHelp message for above
	//
	//go:linkname BuildToolHelp github.com/bazel-contrib/buildtools/v10/config.BuildToolHelp
	BuildToolHelp string

	// ExtraActionFileNameHelp help for extra actions
	//
	//go:linkname ExtraActionFileNameHelp github.com/bazel-contrib/buildtools/v10/config.ExtraActionFileNameHelp
	ExtraActionFileNameHelp string

	// DefaultBinDir is used to query for Bazel's bazel-bin directory.
	//
	//go:linkname DefaultBinDir github.com/bazel-contrib/buildtools/v10/config.DefaultBinDir
	DefaultBinDir string

	// DefaultOutputBase is used to query for Bazel's output base directory.
	//
	//go:linkname DefaultOutputBase github.com/bazel-contrib/buildtools/v10/config.DefaultOutputBase
	DefaultOutputBase string

	// DefaultOutputPath is used to query for Bazel's bazel-out directory.
	//
	//go:linkname DefaultOutputPath github.com/bazel-contrib/buildtools/v10/config.DefaultOutputPath
	DefaultOutputPath string

	// DefaultExtraBuildFlags is internal-only
	//
	//go:linkname DefaultExtraBuildFlags github.com/bazel-contrib/buildtools/v10/config.DefaultExtraBuildFlags
	DefaultExtraBuildFlags []string
)
