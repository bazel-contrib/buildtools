package deps_proto

import (
	"github.com/bazel-contrib/buildtools/v10/deps_proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	_ "unsafe"
)

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/deps_proto.Dependency_Kind instead.
//
//go:fix inline
type Dependency_Kind = deps_proto.Dependency_Kind

// Deprecated: Use the identically named constants in github.com/bazel-contrib/buildtools/v10/deps_proto instead.
//
//go:fix inline
const (
	Dependency_EXPLICIT   = deps_proto.Dependency_EXPLICIT
	Dependency_IMPLICIT   = deps_proto.Dependency_IMPLICIT
	Dependency_UNUSED     = deps_proto.Dependency_UNUSED
	Dependency_INCOMPLETE = deps_proto.Dependency_INCOMPLETE
)

// Enum value maps for Dependency_Kind.
//
// Deprecated: Use the identically named variables in github.com/bazel-contrib/buildtools/v10/deps_proto instead.
var (
	//go:linkname Dependency_Kind_name github.com/bazel-contrib/buildtools/v10/deps_proto.Dependency_Kind_name
	Dependency_Kind_name map[int32]string
	//go:linkname Dependency_Kind_value github.com/bazel-contrib/buildtools/v10/deps_proto.Dependency_Kind_value
	Dependency_Kind_value map[string]int32
)

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/deps_proto.SourceLocation instead.
//
//go:fix inline
type SourceLocation = deps_proto.SourceLocation

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/deps_proto.Dependency instead.
//
//go:fix inline
type Dependency = deps_proto.Dependency

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/deps_proto.Dependencies instead.
//
//go:fix inline
type Dependencies = deps_proto.Dependencies

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/deps_proto.File_deps_proto_deps_proto instead.
//
//go:linkname File_deps_proto_deps_proto github.com/bazel-contrib/buildtools/v10/deps_proto.File_deps_proto_deps_proto
var File_deps_proto_deps_proto protoreflect.FileDescriptor
