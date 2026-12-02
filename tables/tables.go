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

// Tables about what Buildifier can and cannot edit.
// Perhaps eventually this will be
// derived from the BUILD encyclopedia.

package tables

import (
	"github.com/bazel-contrib/buildtools/v10/tables"
	_ "unsafe"
)

// IsLabelArg contains a list of named arguments to a rule call that are
// considered to have a value that can be treated as a label or list of labels.
// There is a separate denylist for rule-specific exceptions.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/tables.IsLabelArg instead.
//
//go:linkname IsLabelArg github.com/bazel-contrib/buildtools/v10/tables.IsLabelArg
var IsLabelArg map[string]bool

// LabelDenylist is the list of call arguments that cannot be
// shortened, because they are not interpreted using the same
// rules as for other labels.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/tables.LabelDenylist instead.
//
//go:linkname LabelDenylist github.com/bazel-contrib/buildtools/v10/tables.LabelDenylist
var LabelDenylist map[string]bool

// By default, edit.types.IsList consults lang.TypeOf to determine if an arg is a list.
// You may override this using IsListArg. Specifying a name here overrides any value
// in lang.TypeOf.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/tables.IsListArg instead.
//
//go:linkname IsListArg github.com/bazel-contrib/buildtools/v10/tables.IsListArg
var IsListArg map[string]bool

// IsSortableListArg contains a list of named arguments to a rule call that are
// considered to be a sortable list . There is a separate denylist for
// rule-specific exceptions.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/tables.IsSortableListArg instead.
//
//go:linkname IsSortableListArg github.com/bazel-contrib/buildtools/v10/tables.IsSortableListArg
var IsSortableListArg map[string]bool

// SortableDenylist records specific rule arguments that must not be reordered.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/tables.SortableDenylist instead.
//
//go:linkname SortableDenylist github.com/bazel-contrib/buildtools/v10/tables.SortableDenylist
var SortableDenylist map[string]bool

// SortableAllowlist records specific rule arguments that are guaranteed to be reorderable
// (format: "rule_name.attribute_name").
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/tables.SortableAllowlist instead.
//
//go:linkname SortableAllowlist github.com/bazel-contrib/buildtools/v10/tables.SortableAllowlist
var SortableAllowlist map[string]bool

// NamePriority maps an argument name to its sorting priority.
//
// NOTE(bazel-team): These are the old buildifier rules. It is likely that this table
// will change, perhaps swapping in a separate table for each call,
// derived from the order used in the Build Encyclopedia.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/tables.NamePriority instead.
//
//go:linkname NamePriority github.com/bazel-contrib/buildtools/v10/tables.NamePriority
var NamePriority map[string]int

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/tables.StripLabelLeadingSlashes instead.
//
//go:linkname StripLabelLeadingSlashes github.com/bazel-contrib/buildtools/v10/tables.StripLabelLeadingSlashes
var StripLabelLeadingSlashes bool

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/tables.ShortenAbsoluteLabelsToRelative instead.
//
//go:linkname ShortenAbsoluteLabelsToRelative github.com/bazel-contrib/buildtools/v10/tables.ShortenAbsoluteLabelsToRelative
var ShortenAbsoluteLabelsToRelative bool

// AndroidNativeRules lists all Android rules that are being migrated from Native to Starlark.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/tables.AndroidNativeRules instead.
//
//go:linkname AndroidNativeRules github.com/bazel-contrib/buildtools/v10/tables.AndroidNativeRules
var AndroidNativeRules []string

// AndroidLoadPath is the load path for the Starlark Android Rules.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/tables.AndroidLoadPath instead.
//
//go:linkname AndroidLoadPath github.com/bazel-contrib/buildtools/v10/tables.AndroidLoadPath
var AndroidLoadPath string

// CcLoadPathPrefix is the load path for the Starlark C++ Rules.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/tables.CcLoadPathPrefix instead.
//
//go:linkname CcLoadPathPrefix github.com/bazel-contrib/buildtools/v10/tables.CcLoadPathPrefix
var CcLoadPathPrefix string

// JavaLoadPathPrefix is the load package for the Starlark Java Rules.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/tables.JavaLoadPathPrefix instead.
//
//go:linkname JavaLoadPathPrefix github.com/bazel-contrib/buildtools/v10/tables.JavaLoadPathPrefix
var JavaLoadPathPrefix string

// ShellLoadPathPrefix is the load package for the Starlark Shell Rules.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/tables.ShellLoadPathPrefix instead.
//
//go:linkname ShellLoadPathPrefix github.com/bazel-contrib/buildtools/v10/tables.ShellLoadPathPrefix
var ShellLoadPathPrefix string

// PyNativeRules lists all Python rules that are being migrated from Native to Starlark.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/tables.PyNativeRules instead.
//
//go:linkname PyNativeRules github.com/bazel-contrib/buildtools/v10/tables.PyNativeRules
var PyNativeRules []string

// PyLoadPath is the load path for the Starlark Python Rules.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/tables.PyLoadPath instead.
//
//go:linkname PyLoadPath github.com/bazel-contrib/buildtools/v10/tables.PyLoadPath
var PyLoadPath string

// ProtoLoadPathPrefix is the load path prefix for the Starlark Proto Rules.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/tables.ProtoLoadPathPrefix instead.
//
//go:linkname ProtoLoadPathPrefix github.com/bazel-contrib/buildtools/v10/tables.ProtoLoadPathPrefix
var ProtoLoadPathPrefix string

// ModuleToLegacyRepoName contains the mapping from module name to WORKSPACE repository name
// for modules with load fixes if those names are different.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/tables.ModuleToLegacyRepoName instead.
//
//go:linkname ModuleToLegacyRepoName github.com/bazel-contrib/buildtools/v10/tables.ModuleToLegacyRepoName
var ModuleToLegacyRepoName map[string]string

// IsModuleOverride contains the names of all Bzlmod module overrides available in MODULE.bazel.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/tables.IsModuleOverride instead.
//
//go:linkname IsModuleOverride github.com/bazel-contrib/buildtools/v10/tables.IsModuleOverride
var IsModuleOverride map[string]bool

// AllowedSymbolLoadLocations contains locations for loading rules that are allowed to be used.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/tables.AllowedSymbolLoadLocations instead.
//
//go:linkname AllowedSymbolLoadLocations github.com/bazel-contrib/buildtools/v10/tables.AllowedSymbolLoadLocations
var AllowedSymbolLoadLocations map[string]map[string]bool

// OverrideTables allows a user of the build package to override the special-case rules. The user-provided tables replace the built-in tables.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/tables.OverrideTables instead.
//
//go:fix inline
func OverrideTables(labelArg, denylist, listArg, sortableListArg, sortDenylist, sortAllowlist map[string]bool, namePriority map[string]int, stripLabelLeadingSlashes, shortenAbsoluteLabelsToRelative bool, symbolLoadLocation map[string][]string) {
	tables.OverrideTables(labelArg, denylist, listArg, sortableListArg, sortDenylist, sortAllowlist, namePriority, stripLabelLeadingSlashes, shortenAbsoluteLabelsToRelative, symbolLoadLocation)
}

// MergeTables allows a user of the build package to override the special-case rules. The user-provided tables are merged into the built-in tables.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/tables.MergeTables instead.
//
//go:fix inline
func MergeTables(labelArg, denylist, listArg, sortableListArg, sortDenylist, sortAllowlist map[string]bool, namePriority map[string]int, stripLabelLeadingSlashes, shortenAbsoluteLabelsToRelative bool, symbolLoadLocation map[string][]string) {
	tables.MergeTables(labelArg, denylist, listArg, sortableListArg, sortDenylist, sortAllowlist, namePriority, stripLabelLeadingSlashes, shortenAbsoluteLabelsToRelative, symbolLoadLocation)
}
