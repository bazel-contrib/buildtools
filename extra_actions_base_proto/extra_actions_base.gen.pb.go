package extra_actions_base_proto

import (
	"github.com/bazel-contrib/buildtools/v10/extra_actions_base_proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/runtime/protoimpl"
	_ "unsafe"
)

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/extra_actions_base_proto.ExtraActionSummary instead.
//
//go:fix inline
type ExtraActionSummary = extra_actions_base_proto.ExtraActionSummary

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/extra_actions_base_proto.DetailedExtraActionInfo instead.
//
//go:fix inline
type DetailedExtraActionInfo = extra_actions_base_proto.DetailedExtraActionInfo

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/extra_actions_base_proto.ExtraActionInfo instead.
//
//go:fix inline
type ExtraActionInfo = extra_actions_base_proto.ExtraActionInfo

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/extra_actions_base_proto.EnvironmentVariable instead.
//
//go:fix inline
type EnvironmentVariable = extra_actions_base_proto.EnvironmentVariable

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/extra_actions_base_proto.SpawnInfo instead.
//
//go:fix inline
type SpawnInfo = extra_actions_base_proto.SpawnInfo

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/extra_actions_base_proto.CppCompileInfo instead.
//
//go:fix inline
type CppCompileInfo = extra_actions_base_proto.CppCompileInfo

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/extra_actions_base_proto.CppLinkInfo instead.
//
//go:fix inline
type CppLinkInfo = extra_actions_base_proto.CppLinkInfo

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/extra_actions_base_proto.JavaCompileInfo instead.
//
//go:fix inline
type JavaCompileInfo = extra_actions_base_proto.JavaCompileInfo

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/extra_actions_base_proto.PythonInfo instead.
//
//go:fix inline
type PythonInfo = extra_actions_base_proto.PythonInfo

// Deprecated: Marked as deprecated in extra_actions_base_proto/extra_actions_base.proto.
//
//go:fix inline
type ExtraActionInfo_StringList = extra_actions_base_proto.ExtraActionInfo_StringList

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/extra_actions_base_proto.ExtraActionInfo_AspectDescriptor instead.
//
//go:fix inline
type ExtraActionInfo_AspectDescriptor = extra_actions_base_proto.ExtraActionInfo_AspectDescriptor

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/extra_actions_base_proto.ExtraActionInfo_AspectDescriptor_StringList instead.
//
//go:fix inline
type ExtraActionInfo_AspectDescriptor_StringList = extra_actions_base_proto.ExtraActionInfo_AspectDescriptor_StringList

// Extension fields to ExtraActionInfo.
//
// Deprecated: Use the identically named variables in github.com/bazel-contrib/buildtools/v10/extra_actions_base_proto instead.
var (
	// optional blaze.SpawnInfo spawn_info = 1003;
	//
	//go:linkname E_SpawnInfo_SpawnInfo github.com/bazel-contrib/buildtools/v10/extra_actions_base_proto.E_SpawnInfo_SpawnInfo
	E_SpawnInfo_SpawnInfo *protoimpl.ExtensionInfo

	// optional blaze.CppCompileInfo cpp_compile_info = 1001;
	//
	//go:linkname E_CppCompileInfo_CppCompileInfo github.com/bazel-contrib/buildtools/v10/extra_actions_base_proto.E_CppCompileInfo_CppCompileInfo
	E_CppCompileInfo_CppCompileInfo *protoimpl.ExtensionInfo

	// optional blaze.CppLinkInfo cpp_link_info = 1002;
	//
	//go:linkname E_CppLinkInfo_CppLinkInfo github.com/bazel-contrib/buildtools/v10/extra_actions_base_proto.E_CppLinkInfo_CppLinkInfo
	E_CppLinkInfo_CppLinkInfo *protoimpl.ExtensionInfo

	// optional blaze.JavaCompileInfo java_compile_info = 1000;
	//
	//go:linkname E_JavaCompileInfo_JavaCompileInfo github.com/bazel-contrib/buildtools/v10/extra_actions_base_proto.E_JavaCompileInfo_JavaCompileInfo
	E_JavaCompileInfo_JavaCompileInfo *protoimpl.ExtensionInfo

	// optional blaze.PythonInfo python_info = 1005;
	//
	//go:linkname E_PythonInfo_PythonInfo github.com/bazel-contrib/buildtools/v10/extra_actions_base_proto.E_PythonInfo_PythonInfo
	E_PythonInfo_PythonInfo *protoimpl.ExtensionInfo
)

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/extra_actions_base_proto.File_extra_actions_base_proto_extra_actions_base_proto instead.
//
//go:linkname File_extra_actions_base_proto_extra_actions_base_proto github.com/bazel-contrib/buildtools/v10/extra_actions_base_proto.File_extra_actions_base_proto_extra_actions_base_proto
var File_extra_actions_base_proto_extra_actions_base_proto protoreflect.FileDescriptor
