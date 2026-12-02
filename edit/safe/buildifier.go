// Package buildifier provides a Buildifier which doesn't call os.exec.
//
// There are some programming frameworks which consider os.exec dangerous.
//
// The package is imported just for its side-effects. For example:
//
//	import _ "github.com/bazelbuild/buildtools/edit/safe"
//
// Deprecated: Import github.com/bazel-contrib/buildtools/v10/edit/safe instead.
package buildifier

// Registers the safe Buildifier with github.com/bazel-contrib/buildtools/v10/edit,
// which github.com/bazelbuild/buildtools/edit forwards to.
import _ "github.com/bazel-contrib/buildtools/v10/edit/safe"
