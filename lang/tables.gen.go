package lang

import (
	_ "github.com/bazel-contrib/buildtools/v10/lang"
	"github.com/bazelbuild/buildtools/build_proto"
	_ "unsafe"
)

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/lang.TypeOf instead.
//
//go:linkname TypeOf github.com/bazel-contrib/buildtools/v10/lang.TypeOf
var TypeOf map[string]build_proto.Attribute_Discriminator
