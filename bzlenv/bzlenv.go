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

// Package bzlenv provides function to create and update a static environment.
package bzlenv

import (
	"github.com/bazel-contrib/buildtools/v10/bzlenv"
	"github.com/bazelbuild/buildtools/build"
)

// ValueKind describes how a binding was declared.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/bzlenv.ValueKind instead.
//
//go:fix inline
type ValueKind = bzlenv.ValueKind

// List of ValueKind values.
//
// Deprecated: Use the identically named constants in github.com/bazel-contrib/buildtools/v10/bzlenv instead.
//
//go:fix inline
const (
	Builtin       = bzlenv.Builtin
	Imported      = bzlenv.Imported
	Global        = bzlenv.Global
	Function      = bzlenv.Function
	Parameter     = bzlenv.Parameter
	Local         = bzlenv.Local
	TypeParameter = bzlenv.TypeParameter
)

// NameInfo represents information about a symbol name.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/bzlenv.NameInfo instead.
//
//go:fix inline
type NameInfo = bzlenv.NameInfo

// Environment represents a static environment (e.g. information about all available symbols).
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/bzlenv.Environment instead.
//
//go:fix inline
type Environment = bzlenv.Environment

// NewEnvironment creates a new empty Environment.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/bzlenv.NewEnvironment instead.
//
//go:fix inline
func NewEnvironment() *Environment {
	return bzlenv.NewEnvironment()
}

// CollectLValues returns the list of identifiers that are assigned (assuming that node is a valid
// LValue). For example, it returns `a`, `b` and `c` for the input `a, (b, c)`.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/bzlenv.CollectLValues instead.
//
//go:fix inline
func CollectLValues(node build.Expr) []*build.Ident {
	return bzlenv.CollectLValues(node)
}

// WalkOnceWithEnvironment calls fct on every child of node, while maintaining the Environment of all available symbols.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/bzlenv.WalkOnceWithEnvironment instead.
//
//go:fix inline
func WalkOnceWithEnvironment(node build.Expr, env *Environment, fct func(e *build.Expr, env *Environment)) {
	bzlenv.WalkOnceWithEnvironment(node, env, fct)
}
