# github.com/bazelbuild/buildtools (v1 compatibility module)

This branch contains `v1` of the Go module `github.com/bazelbuild/buildtools`.
Development happens on the `main` branch, which contains the Go module
[`github.com/bazel-contrib/buildtools/v10`](https://pkg.go.dev/github.com/bazel-contrib/buildtools/v10).

Before v10, buildtools releases weren't usable as Go module versions, so Go
users depended on `v0.0.0-...` pseudo-versions of
`github.com/bazelbuild/buildtools`. Every package in this module forwards to
the corresponding package of the v10 module, so you can upgrade with

```sh
go get github.com/bazelbuild/buildtools@v1
```

without changing your code. Like v10, this module requires Go 1.26 or later.

The v1 and v10 packages can be used interchangeably, also within the same
program:

* Types are aliases of the v10 types.
* Constants refer to the v10 constants.
* Functions call the v10 functions.
* Variables are linked to the v10 variables with `//go:linkname`, so that both
  refer to the same storage: assigning to `tables.IsLabelArg` or `file.WriteFile`
  through either module affects both.

  As a consequence, the linker doesn't know the variables under their v1
  names. `-ldflags=-X=...` flags that set string variables such as
  `config.DefaultBuildTool` or `tables.PyLoadPath` are silently ignored when
  they use the v1 import path. Use the v10 import path instead, for example
  `-X=github.com/bazel-contrib/buildtools/v10/config.DefaultBuildTool=...`.

The exported API is the one of the last commit before the module was renamed
(`eaa4d12`).

The commands `buildifier`, `buildozer`, `unused_deps` and `generatetables` are
the unmodified sources of that commit, built against this module. Commands
such as `go install github.com/bazelbuild/buildtools/buildifier@latest` keep
working and install the version of the tool that matches the v10 version
required by this module. To get the latest release, prefer:

```sh
go install github.com/bazel-contrib/buildtools/v10/buildifier@latest
```

## Migrating to v10

All declarations in this module are deprecated. With Go 1.26 or later, run

```sh
go fix ./...
```

to rewrite references to functions, types and constants to the v10 module.
Variables can't be rewritten automatically: replace the remaining
`github.com/bazelbuild/buildtools/...` imports with
`github.com/bazel-contrib/buildtools/v10/...`.
