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

// Warnings for incompatible changes in the Bazel API

package warn

import (
	"github.com/bazel-contrib/buildtools/v10/warn"
	"github.com/bazelbuild/buildtools/build"
)

// NotLoadedFunctionUsageCheck checks whether there's a usage of a given not imported function in the file
// and adds a load statement if necessary.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/warn.NotLoadedFunctionUsageCheck instead.
//
//go:fix inline
func NotLoadedFunctionUsageCheck(f *build.File, fileReader *FileReader, globals []string, loadFrom string) []*LinterFinding {
	return warn.NotLoadedFunctionUsageCheck(f, fileReader, globals, loadFrom)
}

// NotLoadedSymbolUsageCheck checks whether there's a usage of a given not imported function in the file
// and adds a load statement if necessary.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/warn.NotLoadedSymbolUsageCheck instead.
//
//go:fix inline
func NotLoadedSymbolUsageCheck(f *build.File, fileReader *FileReader, globals []string, loadFrom string) []*LinterFinding {
	return warn.NotLoadedSymbolUsageCheck(f, fileReader, globals, loadFrom)
}

// NativeCcRulesWarning produces a warning for missing loads of cc rules
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/warn.NativeCcRulesWarning instead.
//
//go:fix inline
func NativeCcRulesWarning(rule string) func(f *build.File, fileReader *FileReader) []*LinterFinding {
	return warn.NativeCcRulesWarning(rule)
}

// NativeCcToolchainRulesWarning produces a warning for missing loads of cc toolchain rules
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/warn.NativeCcToolchainRulesWarning instead.
//
//go:fix inline
func NativeCcToolchainRulesWarning(rule string) func(f *build.File, fileReader *FileReader) []*LinterFinding {
	return warn.NativeCcToolchainRulesWarning(rule)
}

// NativeCcSymbolsWarning produces a warning for missing loads of cc top-level symbols
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/warn.NativeCcSymbolsWarning instead.
//
//go:fix inline
func NativeCcSymbolsWarning(symbol string, bzlfile string) func(f *build.File, fileReader *FileReader) []*LinterFinding {
	return warn.NativeCcSymbolsWarning(symbol, bzlfile)
}

// NativeJavaRulesWarning produces a warning for missing loads of java rules
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/warn.NativeJavaRulesWarning instead.
//
//go:fix inline
func NativeJavaRulesWarning(rule string) func(f *build.File, fileReader *FileReader) []*LinterFinding {
	return warn.NativeJavaRulesWarning(rule)
}

// NativeJavaToolchainRulesWarning produces a warning for missing loads of java toolchain rules
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/warn.NativeJavaToolchainRulesWarning instead.
//
//go:fix inline
func NativeJavaToolchainRulesWarning(rule string) func(f *build.File, fileReader *FileReader) []*LinterFinding {
	return warn.NativeJavaToolchainRulesWarning(rule)
}

// NativeJavaSymbolsWarning produces a warning for missing loads of java top-level symbols
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/warn.NativeJavaSymbolsWarning instead.
//
//go:fix inline
func NativeJavaSymbolsWarning(symbol string, bzlfile string) func(f *build.File, fileReader *FileReader) []*LinterFinding {
	return warn.NativeJavaSymbolsWarning(symbol, bzlfile)
}

// NativeProtoRulesWarning produces a warning for missing loads of proto rules
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/warn.NativeProtoRulesWarning instead.
//
//go:fix inline
func NativeProtoRulesWarning(rule string) func(f *build.File, fileReader *FileReader) []*LinterFinding {
	return warn.NativeProtoRulesWarning(rule)
}

// NativeShellRulesWarning produces a warning for missing loads of shell rules
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/warn.NativeShellRulesWarning instead.
//
//go:fix inline
func NativeShellRulesWarning(rule string) func(f *build.File, fileReader *FileReader) []*LinterFinding {
	return warn.NativeShellRulesWarning(rule)
}
