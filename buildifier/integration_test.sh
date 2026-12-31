#!/bin/bash

# --- begin runfiles.bash initialization ---
# Copy-pasted from Bazel's Bash runfiles library (tools/bash/runfiles/runfiles.bash).
set -euo pipefail
if [[ ! -d "${RUNFILES_DIR:-/dev/null}" && ! -f "${RUNFILES_MANIFEST_FILE:-/dev/null}" ]]; then
  if [[ -f "$0.runfiles_manifest" ]]; then
    export RUNFILES_MANIFEST_FILE="$0.runfiles_manifest"
  elif [[ -f "$0.runfiles/MANIFEST" ]]; then
    export RUNFILES_MANIFEST_FILE="$0.runfiles/MANIFEST"
  elif [[ -f "$0.runfiles/bazel_tools/tools/bash/runfiles/runfiles.bash" ]]; then
    export RUNFILES_DIR="$0.runfiles"
  fi
fi
if [[ -f "${RUNFILES_DIR:-/dev/null}/bazel_tools/tools/bash/runfiles/runfiles.bash" ]]; then
  source "${RUNFILES_DIR}/bazel_tools/tools/bash/runfiles/runfiles.bash"
elif [[ -f "${RUNFILES_MANIFEST_FILE:-/dev/null}" ]]; then
  source "$(grep -m1 "^bazel_tools/tools/bash/runfiles/runfiles.bash " \
            "$RUNFILES_MANIFEST_FILE" | cut -d ' ' -f 2-)"
else
  echo >&2 "ERROR: cannot find @bazel_tools//tools/bash/runfiles:runfiles.bash"
  exit 1
fi
# --- end runfiles.bash initialization ---

die () {
  echo "$1" 1>&2
  exit 1
}

[[ "$1" =~ external/* ]] && buildifier="${{1#external/}}" || buildifier="$TEST_WORKSPACE/$1"
buildifier="$(rlocation "$buildifier")"

touch WORKSPACE.bazel
[[ -d test_dir ]] && rm -r test_dir
mkdir -p test_dir/subdir
mkdir -p golden
INPUT="load(':foo.bzl', 'foo'); foo(tags=['b', 'a'],srcs=['d', 'c'])"  # formatted differently in build and bzl modes
echo -e "$INPUT" > test_dir/BUILD
echo -e "$INPUT" > test_dir/test.bzl
echo -e "$INPUT" > test_dir/subdir/test.bzl
echo -e "$INPUT" > test_dir/subdir/build  # lowercase, should be ignored by -r
echo -e "$INPUT" > test.bzl  # outside the test_dir directory
echo -e "$INPUT" > test2.bzl  # outside the test_dir directory
echo -e "not valid +" > test_dir/foo.bar
echo -e '{ "type": "build" }' > test_dir/.buildifier.test.json # demonstrate config file works by overriding input type to format a bzl file as a BUILD file.
mkdir test_dir/workspace  # name of a starlark file, but a directory
mkdir test_dir/.git  # contents should be ignored
echo -e "a+b" > test_dir/.git/git.bzl
mkdir -p test_dir/excluded/nested
echo -e "$INPUT" > test_dir/excluded/nested/excluded.bzl
cat > test_dir/MODULE.bazel <<'EOF'
module(name='my-module',version='1.0',compatibility_level=1)
include("cpp.MODULE.bazel")

include("go.MODULE.bazel")
include("web.MODULE.bazel")
bazel_dep(name='rules_cc',version='0.0.1')
bazel_dep(name='protobuf',repo_name='com_google_protobuf',version='3.19.0')
bazel_dep(
    name='rules_go',
    version='0.37.0',
    repo_name='io_bazel_rules_go',
)
go_sdk=use_extension("@io_bazel_rules_go//go:extensions.bzl","go_sdk")
# Known to exist since it is instantiated by rules_go itself.
use_repo(go_sdk,"go_default_sdk")
non_module_deps = use_extension("//internal/bzlmod:non_module_deps.bzl","non_module_deps")
use_repo(
    non_module_deps,
    "bazel_gazelle_go_repository_tools",
    "bazel_gazelle_go_repository_config",
    "bazel_gazelle_go_repository_cache",
)
rules_go_non_module_deps = use_extension("@io_bazel_rules_go//go/private:extensions.bzl","non_module_dependencies",dev_dependency=True)
use_repo(rules_go_non_module_deps,"go_googleapis")
go_deps  =  use_extension("//:extensions.bzl",  "go_deps")
go_deps.from_file(go_mod = "//:go.mod")
use_repo(
    go_deps,
    "com_github_fsnotify_fsnotify",
    "com_github_fsnotify_fsnotify",
    "com_github_bmatcuk_doublestar_v4",
    "com_github_bazelbuild_buildtools",
    "com_github_google_go_cmp",
    "com_github_pelletier_go_toml",
    "org_golang_x_mod",
    "com_github_pmezard_go_difflib",
    # Separated by comment.
    "org_golang_x_sync",
    "org_golang_x_tools",
    # Used internally by the go_deps module extension.
    "bazel_gazelle_go_repository_directives",
    c = "a",
    b = "b",
    a = "c",
)
go_deps.module(name = "foo")
use_repo(go_deps, "foo")
bazel_dep(name="foo",version="1.0")
git_override(module_name="foo",remote="foo.git",commit="1234567890")
bazel_dep(name="bar",version="1.0")
archive_override(module_name="not_bar",integrity="sha256-1234567890")
# do not sort
use_repo(go_deps, "b", "b", "a")
use_repo(
    # do not sort
    go_deps,
    "b",
    "b",
    "a",
)
use_repo(
    go_deps,
    # do not sort
    "b",
    "b",
    "a",
)

bazel_dep(name='prod_dep',version='3.19.0')
bazel_dep(name='other_prod_dep',version='3.19.0',dev_dependency=False)
bazel_dep(name='dev_dep',version='3.19.0',dev_dependency=True)
bazel_dep(name = "weird_dep", version = "3.19.0", dev_dependency = "True" == "True")
bazel_dep(name='yet_another_prod_dep',version='3.19.0')
EOF

cat > test_dir/REPO.bazel <<'EOF'
repo(default_visibility='//visibility:private',default_testonly=False)
EOF

cat > test_dir/VENDOR.bazel << 'EOF'
ignore ('foo')
EOF

cp test_dir/foo.bar golden/foo.bar
cp test_dir/subdir/build golden/build
cp test_dir/.git/git.bzl golden/git.bzl
cp test_dir/excluded/nested/excluded.bzl golden/excluded.bzl

"$buildifier" < test_dir/BUILD > stdout
"$buildifier" -r --exclude='excluded/*' test_dir
"$buildifier" test.bzl
"$buildifier" --path=foo.bzl test2.bzl
"$buildifier" --config=test_dir/.buildifier.test.json < test_dir/test.bzl > test_dir/test.bzl.BUILD.out
"$buildifier" --config=example > test_dir/.buildifier.example.json

cat > golden/BUILD.golden <<EOF
load(":foo.bzl", "foo")

foo(
    srcs = [
        "c",
        "d",
    ],
    tags = [
        "a",
        "b",
    ],
)
EOF

cat > golden/test.bzl.golden <<EOF
load(":foo.bzl", "foo")

foo(tags = ["b", "a"], srcs = ["d", "c"])
EOF

cat > golden/MODULE.bazel.golden <<EOF
module(
    name = "my-module",
    version = "1.0",
    compatibility_level = 1,
)

include("cpp.MODULE.bazel")
include("go.MODULE.bazel")
include("web.MODULE.bazel")

bazel_dep(name = "rules_cc", version = "0.0.1")
bazel_dep(name = "protobuf", version = "3.19.0", repo_name = "com_google_protobuf")
bazel_dep(
    name = "rules_go",
    version = "0.37.0",
    repo_name = "io_bazel_rules_go",
)

go_sdk = use_extension("@io_bazel_rules_go//go:extensions.bzl", "go_sdk")

# Known to exist since it is instantiated by rules_go itself.
use_repo(go_sdk, "go_default_sdk")

non_module_deps = use_extension("//internal/bzlmod:non_module_deps.bzl", "non_module_deps")
use_repo(
    non_module_deps,
    "bazel_gazelle_go_repository_cache",
    "bazel_gazelle_go_repository_config",
    "bazel_gazelle_go_repository_tools",
)

rules_go_non_module_deps = use_extension("@io_bazel_rules_go//go/private:extensions.bzl", "non_module_dependencies", dev_dependency = True)
use_repo(rules_go_non_module_deps, "go_googleapis")

go_deps = use_extension("//:extensions.bzl", "go_deps")
go_deps.from_file(go_mod = "//:go.mod")
use_repo(
    go_deps,
    "com_github_bazelbuild_buildtools",
    "com_github_bmatcuk_doublestar_v4",
    "com_github_fsnotify_fsnotify",
    "com_github_google_go_cmp",
    "com_github_pelletier_go_toml",
    "com_github_pmezard_go_difflib",
    "org_golang_x_mod",
    # Separated by comment.
    "org_golang_x_sync",
    "org_golang_x_tools",
    # Used internally by the go_deps module extension.
    "bazel_gazelle_go_repository_directives",
    a = "c",
    b = "b",
    c = "a",
)

go_deps.module(name = "foo")
use_repo(go_deps, "foo")

bazel_dep(name = "foo", version = "1.0")
git_override(
    module_name = "foo",
    commit = "1234567890",
    remote = "foo.git",
)

bazel_dep(name = "bar", version = "1.0")

archive_override(
    module_name = "not_bar",
    integrity = "sha256-1234567890",
)

# do not sort
use_repo(go_deps, "b", "a")
use_repo(
    # do not sort
    go_deps,
    "b",
    "a",
)
use_repo(
    go_deps,
    # do not sort
    "b",
    "a",
)

bazel_dep(name = "prod_dep", version = "3.19.0")
bazel_dep(name = "other_prod_dep", version = "3.19.0", dev_dependency = False)

bazel_dep(name = "dev_dep", version = "3.19.0", dev_dependency = True)
bazel_dep(name = "weird_dep", version = "3.19.0", dev_dependency = "True" == "True")

bazel_dep(name = "yet_another_prod_dep", version = "3.19.0")
EOF

cat > golden/REPO.bazel.golden <<'EOF'
repo(
    default_testonly = False,
    default_visibility = "//visibility:private",
)
EOF

cat > golden/VENDOR.bazel.golden <<'EOF'
ignore("foo")
EOF

cat > golden/.buildifier.example.json <<EOF
{
  "type": "auto",
  "mode": "fix",
  "lint": "fix",
  "warningsList": [
    "allowed-symbol-load-locations",
    "attr-applicable_licenses",
    "attr-cfg",
    "attr-license",
    "attr-licenses",
    "attr-non-empty",
    "attr-output-default",
    "attr-single-file",
    "build-args-kwargs",
    "bzl-visibility",
    "confusing-name",
    "constant-glob",
    "ctx-actions",
    "ctx-args",
    "deprecated-function",
    "depset-items",
    "depset-iteration",
    "depset-union",
    "dict-concatenation",
    "dict-method-named-arg",
    "duplicated-name",
    "filetype",
    "function-docstring",
    "function-docstring-args",
    "function-docstring-header",
    "function-docstring-return",
    "git-repository",
    "http-archive",
    "integer-division",
    "keyword-positional-params",
    "list-append",
    "load",
    "make-location",
    "module-docstring",
    "name-conventions",
    "native-android",
    "native-build",
    "native-cc-binary",
    "native-cc-common",
    "native-cc-debug-package-info",
    "native-cc-fdo-prefetch-hints",
    "native-cc-fdo-profile",
    "native-cc-import",
    "native-cc-info",
    "native-cc-library",
    "native-cc-memprof-profile",
    "native-cc-objc-import",
    "native-cc-objc-library",
    "native-cc-propeller-optimize",
    "native-cc-proto",
    "native-cc-shared-library",
    "native-cc-shared-library-hint-info",
    "native-cc-shared-library-info",
    "native-cc-test",
    "native-cc-toolchain",
    "native-cc-toolchain-suite",
    "native-java-binary",
    "native-java-common",
    "native-java-import",
    "native-java-info",
    "native-java-library",
    "native-java-lite-proto",
    "native-java-package-config",
    "native-java-plugin",
    "native-java-plugin-info",
    "native-java-proto",
    "native-java-runtime",
    "native-java-test",
    "native-java-toolchain",
    "native-package",
    "native-proto",
    "native-proto-common",
    "native-proto-info",
    "native-proto-lang-toolchain",
    "native-proto-lang-toolchain-info",
    "native-py",
    "native-sh-binary",
    "native-sh-library",
    "native-sh-test",
    "no-effect",
    "output-group",
    "overly-nested-depset",
    "package-name",
    "package-on-top",
    "positional-args",
    "print",
    "provider-params",
    "redefined-variable",
    "repository-name",
    "return-value",
    "rule-impl-return",
    "skylark-comment",
    "skylark-docstring",
    "string-iteration",
    "uninitialized",
    "unnamed-macro",
    "unreachable",
    "unsorted-dict-items",
    "unused-variable"
  ]
}
EOF

diff -u test_dir/BUILD golden/BUILD.golden
diff -u test_dir/test.bzl golden/test.bzl.golden
diff -u test_dir/subdir/test.bzl golden/test.bzl.golden
diff -u test_dir/test.bzl.BUILD.out golden/BUILD.golden
diff -u test_dir/subdir/build golden/build
diff -u test_dir/foo.bar golden/foo.bar
diff -u test.bzl golden/test.bzl.golden
diff -u test2.bzl golden/test.bzl.golden
diff -u stdout golden/test.bzl.golden
diff -u test_dir/.git/git.bzl golden/git.bzl
diff -u test_dir/excluded/nested/excluded.bzl golden/excluded.bzl
diff -u test_dir/MODULE.bazel golden/MODULE.bazel.golden
diff -u test_dir/REPO.bazel golden/REPO.bazel.golden
diff -u test_dir/VENDOR.bazel golden/VENDOR.bazel.golden
diff -u test_dir/.buildifier.example.json golden/.buildifier.example.json

# Workspace ignores only apply when requested.
(
  cd test_dir
  echo excluded > .bazelignore
  "$buildifier" -r -respect_ignores excluded 2> ../stderr
  grep -Fxq 'buildifier: warning: skipping excluded path excluded' ../stderr || die "Missing warning for an excluded directory"
  "$buildifier" -r -respect_ignores excluded/nested/excluded.bzl 2> ../stderr
  grep -Fxq 'buildifier: warning: skipping excluded path excluded/nested/excluded.bzl' ../stderr || die "Missing warning for an excluded file"
  diff -u excluded/nested/excluded.bzl ../golden/excluded.bzl
  "$buildifier" -r excluded
  diff -u excluded/nested/excluded.bzl ../golden/test.bzl.golden
)

# An unsupported ignore expression in a later workspace must fail before
# formatting files that were already discovered.
(
  mkdir -p computed_ignores
  echo 'ignore_directories(["vendor"] + ["generated"])' > computed_ignores/REPO.bazel
  cp golden/excluded.bzl test_dir/untouched.bzl
  ret=0
  "$buildifier" -r -respect_ignores test_dir/untouched.bzl computed_ignores 2> stderr || ret=$?
  [[ $ret -eq 3 ]] || die "Unsupported ignore_directories expression: expected exit 3, got $ret"
  grep -Fq 'ignore_directories()' stderr || die "Missing ignore_directories diagnostic"
  diff -u test_dir/untouched.bzl golden/excluded.bzl
)

# A nested workspace is also subject to the ignores of the workspace around
# it, wherever the search starts.
(
  mkdir -p nested_ws/e2e
  touch nested_ws/MODULE.bazel nested_ws/e2e/MODULE.bazel
  echo e2e > nested_ws/.bazelignore
  cp golden/excluded.bzl nested_ws/e2e/defs.bzl
  "$buildifier" -r -respect_ignores nested_ws nested_ws/e2e nested_ws/e2e/defs.bzl
  (cd nested_ws/e2e && "$buildifier" -r -respect_ignores .)
  diff -u nested_ws/e2e/defs.bzl golden/excluded.bzl
)

# Like Bazel, reject an absolute .bazelignore entry before formatting anything.
(
  mkdir -p absolute_ignore
  touch absolute_ignore/MODULE.bazel
  echo /abs > absolute_ignore/.bazelignore
  cp golden/excluded.bzl absolute_ignore/defs.bzl
  ret=0
  "$buildifier" -r -respect_ignores absolute_ignore 2> stderr || ret=$?
  [[ $ret -eq 3 ]] || die "Absolute .bazelignore entry: expected exit 3, got $ret"
  grep -Fq 'cannot be an absolute path' stderr || die "Missing .bazelignore diagnostic"
  diff -u absolute_ignore/defs.bzl golden/excluded.bzl
)

# As in Bazel's glob(), a leading dot must be matched explicitly.
(
  mkdir -p dot_rule
  touch dot_rule/MODULE.bazel
  cp golden/excluded.bzl dot_rule/.hidden.bzl
  "$buildifier" -r -exclude='.*.bzl' dot_rule
  diff -u dot_rule/.hidden.bzl golden/excluded.bzl
  "$buildifier" -r -exclude='*.bzl' dot_rule
  diff -u dot_rule/.hidden.bzl golden/test.bzl.golden
)

# An invalid exclude pattern is reported even without -r.
(
  ret=0
  "$buildifier" -exclude='/abs/**' test.bzl 2> stderr || ret=$?
  [[ $ret -eq 2 ]] || die "Invalid exclude pattern: expected exit 2, got $ret"
  grep -Fq 'invalid exclude pattern "/abs/**"' stderr || die "Missing exclude pattern diagnostic"
)

# Test run on a directory without -r
"$buildifier" test_dir || ret=$?
if [[ $ret -ne 3 ]]; then
  die "Directory without -r: expected buildifier to exit with 3, actual: $ret"
fi

# Test the linter

cat > test_dir/to_fix.bzl <<EOF
load("//foo/bar/internal/baz:module.bzl", "b")

b()
a = 1 / 2
d = {"ê": 2, "é": 1}
attr.foo(bar, cfg = "data")
EOF

cat > test_dir/fixed_golden.bzl <<EOF
load("//foo/bar/internal/baz:module.bzl", "b")

b()
a = 1 // 2
d = {"ê": 2, "é": 1}
attr.foo(bar)
EOF

cat > test_dir/fixed_golden_all.bzl <<EOF
load("//foo/bar/internal/baz:module.bzl", "b")

b()
a = 1 // 2
d = {"é": 1, "ê": 2}
attr.foo(bar)
EOF

cat > test_dir/fixed_golden_dict_cfg.bzl <<EOF
load("//foo/bar/internal/baz:module.bzl", "b")

b()
a = 1 / 2
d = {"é": 1, "ê": 2}
attr.foo(bar)
EOF

cat > test_dir/fixed_golden_cfg.bzl <<EOF
load("//foo/bar/internal/baz:module.bzl", "b")

b()
a = 1 / 2
d = {"ê": 2, "é": 1}
attr.foo(bar)
EOF

cat > test_dir/fix_report_golden <<EOF
test_dir/to_fix_tmp.bzl: applied fixes, 2 warnings left
fixed test_dir/to_fix_tmp.bzl
EOF

error_bzl="test_dir/to_fix_tmp.bzl:1: bzl-visibility: Module \"//foo/bar/internal/baz:module.bzl\" can only be loaded from files located inside \"//foo/bar\", not from \"//to_fix_tmp.bzl\". (https://github.com/bazel-contrib/buildtools/blob/main/WARNINGS.md#bzl-visibility)"
error_docstring="test_dir/to_fix_tmp.bzl:1: module-docstring: The file has no module docstring."$'\n'"A module docstring is a string literal (not a comment) which should be the first statement of a file (it may follow comment lines). (https://github.com/bazel-contrib/buildtools/blob/main/WARNINGS.md#module-docstring)"
error_integer="test_dir/to_fix_tmp.bzl:4: integer-division: The \"/\" operator for integer division is deprecated in favor of \"//\". (https://github.com/bazel-contrib/buildtools/blob/main/WARNINGS.md#integer-division)"
error_dict="test_dir/to_fix_tmp.bzl:5: unsorted-dict-items: Dictionary items are out of their lexicographical order. (https://github.com/bazel-contrib/buildtools/blob/main/WARNINGS.md#unsorted-dict-items)"
error_cfg="test_dir/to_fix_tmp.bzl:6: attr-cfg: cfg = \"data\" for attr definitions has no effect and should be removed. (https://github.com/bazel-contrib/buildtools/blob/main/WARNINGS.md#attr-cfg)"

test_lint () {
  ret=0
  cp test_dir/to_fix.bzl test_dir/to_fix_tmp.bzl
  echo "$4" > golden/error_golden
  with_replaced_dir="${4//test_dir/another_test_dir}"
  echo "${with_replaced_dir//\/\/to_fix_tmp.bzl///another_test_dir/to_fix_tmp.bzl}" > golden/error_golden_another

  cat > golden/fix_report_golden <<EOF
test_dir/to_fix_tmp.bzl: applied fixes, $5 warnings left
fixed test_dir/to_fix_tmp.bzl
EOF

  # --lint=warn with --mode=check
  $buildifier --mode=check --lint=warn $2 test_dir/to_fix_tmp.bzl 2> test_dir/error || ret=$?
  if [[ $ret -ne 4 ]]; then
    die "$1: warn: Expected buildifier to exit with 4, actual: $ret"
  fi
  diff -u test_dir/error golden/error_golden || die "$1: wrong console output for --mode=check --lint=warn"
  diff -u test_dir/to_fix.bzl test_dir/to_fix.bzl || die "$1: --mode=check --lint=warn shouldn't modify files"

  # --lint=warn
  $buildifier --lint=warn $2 test_dir/to_fix_tmp.bzl 2> test_dir/error || ret=$?
  if [[ $ret -ne 4 ]]; then
    die "$1: warn: Expected buildifier to exit with 4, actual: $ret"
  fi
  diff -u test_dir/error golden/error_golden || die "$1: wrong console output for --lint=warn"

  # --lint=warn with --path
  $buildifier --lint=warn --path=another_test_dir/to_fix_tmp.bzl $2 test_dir/to_fix_tmp.bzl 2> test_dir/error || ret=$?
  if [[ $ret -ne 4 ]]; then
    die "$1: warn: Expected buildifier to exit with 4, actual: $ret"
  fi
  diff -u test_dir/error golden/error_golden_another || die "$1: wrong console output for --lint=warn and --path"

  # --lint=fix
  $buildifier --lint=fix $2 -v test_dir/to_fix_tmp.bzl 2> test_dir/fix_report || ret=$?
  if [[ $ret -ne 4 ]]; then
    die "$1: fix: Expected buildifier to exit with 4, actual: $ret"
  fi
  diff -u test_dir/to_fix_tmp.bzl $3 || die "$1: wrong file output for --lint=fix"
  diff -u test_dir/fix_report golden/fix_report_golden || die "$1: wrong console output for --lint=fix"
}

test_lint "default" "" "test_dir/fixed_golden.bzl" "$error_docstring"$'\n'"$error_bzl"$'\n'"$error_integer"$'\n'"$error_cfg" 2
test_lint "all" "--warnings=all" "test_dir/fixed_golden_all.bzl" "$error_docstring"$'\n'"$error_bzl"$'\n'"$error_integer"$'\n'"$error_dict"$'\n'"$error_cfg" 2
test_lint "cfg" "--warnings=attr-cfg" "test_dir/fixed_golden_cfg.bzl" "$error_cfg" 0
test_lint "custom" "--warnings=-bzl-visibility,-integer-division,+unsorted-dict-items" "test_dir/fixed_golden_dict_cfg.bzl" "$error_docstring"$'\n'"$error_dict"$'\n'"$error_cfg" 1

# Test --format=json and --format=sarif

mkdir test_dir/json
cp test_dir/to_fix.bzl test_dir/json

# just not formatted
cat > test_dir/json/to_fix_2.bzl <<EOF
a=b
EOF

# not formatted with rewrites
cat > test_dir/json/to_fix_3.bzl <<EOF
x = 0123
EOF

# formatted, no warnings
cat > test_dir/json/to_fix_4.bzl <<EOF
a = b
EOF

# a file that requires complex rewrites
cat > test_dir/json/to_fix_5.bzl <<'EOF'
load("@aaa//:defs.bzl", "foo")

foo()

cc_library(name = "x")
EOF

cat > test_dir/json/to_fix_6.bzl <<'EOF'
load("@aaa//:defs.bzl", "a", "b", "c")

a()
EOF

# not a starlark file
cat > test_dir/json/foo.bar <<EOF
this is not a starlark file
EOF

cat > golden/json_report_golden <<EOF
{
    "success": false,
    "files": [
        {
            "filename": "to_fix.bzl",
            "formatted": true,
            "valid": true,
            "warnings": [
                {
                    "start": {
                        "line": 1,
                        "column": 6
                    },
                    "end": {
                        "line": 1,
                        "column": 41
                    },
                    "category": "bzl-visibility",
                    "actionable": true,
                    "autoFixable": false,
                    "message": "Module \"//foo/bar/internal/baz:module.bzl\" can only be loaded from files located inside \"//foo/bar\", not from \"//json/to_fix.bzl\".",
                    "url": "https://github.com/bazel-contrib/buildtools/blob/main/WARNINGS.md#bzl-visibility"
                },
                {
                    "start": {
                        "line": 4,
                        "column": 5
                    },
                    "end": {
                        "line": 4,
                        "column": 10
                    },
                    "category": "integer-division",
                    "actionable": true,
                    "autoFixable": true,
                    "message": "The \"/\" operator for integer division is deprecated in favor of \"//\".",
                    "url": "https://github.com/bazel-contrib/buildtools/blob/main/WARNINGS.md#integer-division",
                    "replacement": {
                        "startByte": 59,
                        "endByte": 59,
                        "newText": "/"
                    }
                },
                {
                    "start": {
                        "line": 5,
                        "column": 14
                    },
                    "end": {
                        "line": 5,
                        "column": 20
                    },
                    "category": "unsorted-dict-items",
                    "actionable": true,
                    "autoFixable": true,
                    "message": "Dictionary items are out of their lexicographical order.",
                    "url": "https://github.com/bazel-contrib/buildtools/blob/main/WARNINGS.md#unsorted-dict-items",
                    "replacement": {
                        "startByte": 68,
                        "endByte": 83,
                        "newText": "é\": 1, \"ê\": 2"
                    }
                },
                {
                    "start": {
                        "line": 6,
                        "column": 15
                    },
                    "end": {
                        "line": 6,
                        "column": 27
                    },
                    "category": "attr-cfg",
                    "actionable": true,
                    "autoFixable": true,
                    "message": "cfg = \"data\" for attr definitions has no effect and should be removed.",
                    "url": "https://github.com/bazel-contrib/buildtools/blob/main/WARNINGS.md#attr-cfg",
                    "replacement": {
                        "startByte": 97,
                        "endByte": 111,
                        "newText": ""
                    }
                }
            ]
        },
        {
            "filename": "to_fix_2.bzl",
            "formatted": false,
            "valid": true,
            "warnings": []
        },
        {
            "filename": "to_fix_3.bzl",
            "formatted": false,
            "valid": true,
            "warnings": []
        },
        {
            "filename": "to_fix_4.bzl",
            "formatted": true,
            "valid": true,
            "warnings": []
        }
    ]
}
EOF

cat > golden/json_report_small_golden <<EOF
{
    "success": true,
    "files": [
        {
            "filename": "to_fix_4.bzl",
            "formatted": true,
            "valid": true,
            "warnings": []
        }
    ]
}
EOF

cat > golden/json_report_stdin_golden <<EOF
{
    "success": true,
    "files": [
        {
            "filename": "\u003cstdin\u003e",
            "formatted": true,
            "valid": true,
            "warnings": []
        }
    ]
}
EOF

cat > golden/json_report_invalid_file_golden <<EOF
{
    "success": false,
    "files": [
        {
            "filename": "to_fix_4.bzl",
            "formatted": true,
            "valid": true,
            "warnings": []
        },
        {
            "filename": "foo.bar",
            "formatted": false,
            "valid": false,
            "warnings": []
        }
    ]
}
EOF

cat > golden/json_report_complex_golden <<'EOF'
{
    "success": false,
    "files": [
        {
            "filename": "to_fix_5.bzl",
            "formatted": true,
            "valid": true,
            "warnings": [
                {
                    "start": {
                        "line": 5,
                        "column": 1
                    },
                    "end": {
                        "line": 5,
                        "column": 11
                    },
                    "category": "native-cc-library",
                    "actionable": true,
                    "autoFixable": true,
                    "message": "Function \"cc_library\" is not global anymore and needs to be loaded from \"@rules_cc//cc:cc_library.bzl\".",
                    "url": "https://github.com/bazel-contrib/buildtools/blob/main/WARNINGS.md#native-cc-library",
                    "replacement": {
                        "startByte": 7,
                        "endByte": 7,
                        "newText": "rules_cc//cc:cc_library.bzl\", \"cc_library\")\nload(\"@"
                    }
                }
            ]
        }
    ]
}
EOF

cat > golden/json_report_unused_load_golden <<'EOF'
{
    "success": false,
    "files": [
        {
            "filename": "to_fix_6.bzl",
            "formatted": true,
            "valid": true,
            "warnings": [
                {
                    "start": {
                        "line": 1,
                        "column": 31
                    },
                    "end": {
                        "line": 1,
                        "column": 32
                    },
                    "category": "load",
                    "actionable": true,
                    "autoFixable": true,
                    "message": "Loaded symbol \"b\" is unused. Please remove it.\nTo disable the warning, add '@unused' in a comment.\nIf you want to re-export a symbol, use the following pattern:\n\n    load(..., _b = \"b\", ...)\n    b = _b\n",
                    "url": "https://github.com/bazel-contrib/buildtools/blob/main/WARNINGS.md#load",
                    "replacement": {
                        "startByte": 27,
                        "endByte": 37,
                        "newText": ""
                    }
                },
                {
                    "start": {
                        "line": 1,
                        "column": 36
                    },
                    "end": {
                        "line": 1,
                        "column": 37
                    },
                    "category": "load",
                    "actionable": true,
                    "autoFixable": true,
                    "message": "Loaded symbol \"c\" is unused. Please remove it.\nTo disable the warning, add '@unused' in a comment.\nIf you want to re-export a symbol, use the following pattern:\n\n    load(..., _c = \"c\", ...)\n    c = _c\n",
                    "url": "https://github.com/bazel-contrib/buildtools/blob/main/WARNINGS.md#load",
                    "replacement": {
                        "startByte": 27,
                        "endByte": 37,
                        "newText": ""
                    }
                }
            ]
        }
    ]
}
EOF

cat > golden/sarif_report_golden <<'EOF'
{
    "$schema": "https://json.schemastore.org/sarif-2.1.0.json",
    "version": "2.1.0",
    "runs": [
        {
            "tool": {
                "driver": {
                    "name": "buildifier",
                    "informationUri": "https://github.com/bazel-contrib/buildtools/tree/main/buildifier",
                    "rules": [
                        {
                            "id": "bzl-visibility",
                            "helpUri": "https://github.com/bazel-contrib/buildtools/blob/main/WARNINGS.md#bzl-visibility"
                        },
                        {
                            "id": "integer-division",
                            "helpUri": "https://github.com/bazel-contrib/buildtools/blob/main/WARNINGS.md#integer-division"
                        },
                        {
                            "id": "attr-cfg",
                            "helpUri": "https://github.com/bazel-contrib/buildtools/blob/main/WARNINGS.md#attr-cfg"
                        },
                        {
                            "id": "format",
                            "shortDescription": {
                                "text": "The file is not formatted according to buildifier's rules."
                            }
                        }
                    ]
                }
            },
            "columnKind": "unicodeCodePoints",
            "results": [
                {
                    "ruleId": "bzl-visibility",
                    "ruleIndex": 0,
                    "level": "warning",
                    "message": {
                        "text": "Module \"//foo/bar/internal/baz:module.bzl\" can only be loaded from files located inside \"//foo/bar\", not from \"//json/to_fix.bzl\"."
                    },
                    "locations": [
                        {
                            "physicalLocation": {
                                "artifactLocation": {
                                    "uri": "to_fix.bzl"
                                },
                                "region": {
                                    "startLine": 1,
                                    "startColumn": 6,
                                    "endLine": 1,
                                    "endColumn": 41
                                }
                            }
                        }
                    ]
                },
                {
                    "ruleId": "integer-division",
                    "ruleIndex": 1,
                    "level": "warning",
                    "message": {
                        "text": "The \"/\" operator for integer division is deprecated in favor of \"//\"."
                    },
                    "locations": [
                        {
                            "physicalLocation": {
                                "artifactLocation": {
                                    "uri": "to_fix.bzl"
                                },
                                "region": {
                                    "startLine": 4,
                                    "startColumn": 5,
                                    "endLine": 4,
                                    "endColumn": 10
                                }
                            }
                        }
                    ]
                },
                {
                    "ruleId": "attr-cfg",
                    "ruleIndex": 2,
                    "level": "warning",
                    "message": {
                        "text": "cfg = \"data\" for attr definitions has no effect and should be removed."
                    },
                    "locations": [
                        {
                            "physicalLocation": {
                                "artifactLocation": {
                                    "uri": "to_fix.bzl"
                                },
                                "region": {
                                    "startLine": 6,
                                    "startColumn": 15,
                                    "endLine": 6,
                                    "endColumn": 27
                                }
                            }
                        }
                    ]
                },
                {
                    "ruleId": "format",
                    "ruleIndex": 3,
                    "level": "warning",
                    "message": {
                        "text": "The file needs to be reformatted."
                    },
                    "locations": [
                        {
                            "physicalLocation": {
                                "artifactLocation": {
                                    "uri": "to_fix_2.bzl"
                                }
                            }
                        }
                    ]
                },
                {
                    "ruleId": "format",
                    "ruleIndex": 3,
                    "level": "warning",
                    "message": {
                        "text": "The file needs to be reformatted."
                    },
                    "locations": [
                        {
                            "physicalLocation": {
                                "artifactLocation": {
                                    "uri": "to_fix_3.bzl"
                                }
                            }
                        }
                    ]
                }
            ]
        }
    ]
}
EOF

cat > golden/sarif_report_small_golden <<'EOF'
{
    "$schema": "https://json.schemastore.org/sarif-2.1.0.json",
    "version": "2.1.0",
    "runs": [
        {
            "tool": {
                "driver": {
                    "name": "buildifier",
                    "informationUri": "https://github.com/bazel-contrib/buildtools/tree/main/buildifier",
                    "rules": []
                }
            },
            "columnKind": "unicodeCodePoints",
            "results": []
        }
    ]
}
EOF

cat > golden/sarif_report_stdin_golden <<'EOF'
{
    "$schema": "https://json.schemastore.org/sarif-2.1.0.json",
    "version": "2.1.0",
    "runs": [
        {
            "tool": {
                "driver": {
                    "name": "buildifier",
                    "informationUri": "https://github.com/bazel-contrib/buildtools/tree/main/buildifier",
                    "rules": [
                        {
                            "id": "format",
                            "shortDescription": {
                                "text": "The file is not formatted according to buildifier's rules."
                            }
                        }
                    ]
                }
            },
            "columnKind": "unicodeCodePoints",
            "results": [
                {
                    "ruleId": "format",
                    "ruleIndex": 0,
                    "level": "warning",
                    "message": {
                        "text": "The file needs to be reformatted."
                    },
                    "locations": [
                        {
                            "physicalLocation": {
                                "artifactLocation": {
                                    "uri": "%3Cstdin%3E"
                                }
                            }
                        }
                    ]
                }
            ]
        }
    ]
}
EOF

cat > golden/sarif_report_invalid_file_golden <<'EOF'
{
    "$schema": "https://json.schemastore.org/sarif-2.1.0.json",
    "version": "2.1.0",
    "runs": [
        {
            "tool": {
                "driver": {
                    "name": "buildifier",
                    "informationUri": "https://github.com/bazel-contrib/buildtools/tree/main/buildifier",
                    "rules": [
                        {
                            "id": "parse-error",
                            "shortDescription": {
                                "text": "The file is not a valid Starlark file."
                            }
                        }
                    ]
                }
            },
            "columnKind": "unicodeCodePoints",
            "results": [
                {
                    "ruleId": "parse-error",
                    "ruleIndex": 0,
                    "level": "error",
                    "message": {
                        "text": "The file could not be parsed."
                    },
                    "locations": [
                        {
                            "physicalLocation": {
                                "artifactLocation": {
                                    "uri": "foo.bar"
                                }
                            }
                        }
                    ]
                }
            ]
        }
    ]
}
EOF

cd test_dir/json

$buildifier --mode=check --format=json --lint=warn --warnings=-module-docstring,+unsorted-dict-items -v to_fix.bzl to_fix_2.bzl to_fix_3.bzl to_fix_4.bzl > json_report
diff -u json_report ../../golden/json_report_golden || die "$1: wrong console output for --mode=check --format=json --lint=warn with many files"

$buildifier --mode=check --format=json --lint=warn --warnings=-module-docstring -v to_fix_4.bzl > json_report
diff -u json_report ../../golden/json_report_small_golden || die "$1: wrong console output for --mode=check --format=json --lint=warn with a single file"

$buildifier --mode=check --format=json --lint=warn --warnings=-module-docstring -v < to_fix_4.bzl > json_report
diff -u json_report ../../golden/json_report_stdin_golden || die "$1: wrong console output for --mode=check --format=json --lint=warn with stdin"

$buildifier --mode=check --format=json --lint=warn --warnings=-module-docstring -v to_fix_4.bzl foo.bar > json_report
diff -u json_report ../../golden/json_report_invalid_file_golden || die "$1: wrong console output for --mode=check --format=json --lint=warn with an invalid file"

$buildifier --mode=check --format=json --lint=warn --warnings=native-cc-library -v to_fix_5.bzl > json_report
diff -u json_report ../../golden/json_report_complex_golden || die "$1: wrong console output for --mode=check --format=json --lint=warn with an complex file"

$buildifier --mode=check --format=json --lint=warn --warnings=load -v to_fix_6.bzl > json_report
diff -u json_report ../../golden/json_report_unused_load_golden || die "$1: wrong console output for --mode=check --format=json --lint=warn with several unused loaded symbols"

$buildifier --mode=check --format=sarif --lint=warn --warnings=-module-docstring -v to_fix.bzl to_fix_2.bzl to_fix_3.bzl to_fix_4.bzl > sarif_report
diff -u sarif_report ../../golden/sarif_report_golden || die "$1: wrong console output for --mode=check --format=sarif --lint=warn with many files"

$buildifier --mode=check --format=sarif --lint=warn --warnings=-module-docstring -v to_fix_4.bzl > sarif_report
diff -u sarif_report ../../golden/sarif_report_small_golden || die "$1: wrong console output for --mode=check --format=sarif --lint=warn with a single file"

$buildifier --mode=check --format=sarif --lint=warn --warnings=-module-docstring -v < to_fix_2.bzl > sarif_report
diff -u sarif_report ../../golden/sarif_report_stdin_golden || die "$1: wrong console output for --mode=check --format=sarif --lint=warn with stdin"

$buildifier --mode=check --format=sarif --lint=warn --warnings=-module-docstring -v to_fix_4.bzl foo.bar > sarif_report
diff -u sarif_report ../../golden/sarif_report_invalid_file_golden || die "$1: wrong console output for --mode=check --format=sarif --lint=warn with an invalid file"

cd ../..

# Test the multifile functionality

mkdir multifile
cd multifile

cat > lib.bzl <<EOF
def foo():
  """
  This is a function foo.

  Please use it in favor of the
  deprecated function bar
  """
  pass

def bar():
  """
  This is a function bar.

  Deprecated:
    please use foo instead.
  """
  pass
EOF

touch WORKSPACE

cat > BUILD <<EOF
load(":lib.bzl", "foo", "bar")
load(":nonexistent.bzl", "foo2", "bar2")
EOF

cat > report_golden <<EOF
BUILD:1: deprecated-function: The function "bar" defined in "//lib.bzl" is deprecated. (https://github.com/bazel-contrib/buildtools/blob/main/WARNINGS.md#deprecated-function)
EOF

$buildifier --lint=warn --warnings=deprecated-function BUILD 2> report || ret=$?
diff -u report_golden report || die "$1: wrong console output for multifile warnings (WORKSPACE exists)"

cd ..

# Test allowed symbol load locations

mkdir test_dir/allowed_locations
cd test_dir/allowed_locations

cat > BUILD <<EOF
load(":f.bzl", "s1", "s2")
load(":a.bzl", "s3")
load(":a.bzl", "s4")
EOF

cat > buildifier.tables <<EOF
{
  "AllowedSymbolLoadLocations": {
    "s1": [":z.bzl"],
    "s3": [":y.bzl", ":x.bzl"],
    "s4": [":a.bzl"]
  }
}
EOF

cat > report_golden <<EOF
BUILD:1: allowed-symbol-load-locations: Symbol "s1" must be loaded from :z.bzl. (https://github.com/bazel-contrib/buildtools/blob/main/WARNINGS.md#allowed-symbol-load-locations)
BUILD:2: allowed-symbol-load-locations: Symbol "s3" must be loaded from one of the allowed locations: :x.bzl, :y.bzl. (https://github.com/bazel-contrib/buildtools/blob/main/WARNINGS.md#allowed-symbol-load-locations)
EOF

$buildifier --lint=warn --warnings=allowed-symbol-load-locations -tables=buildifier.tables BUILD 2> report || true
diff -u report_golden report || die "$1: wrong console output for allowed symbol load locations"

# A table file named in a config file is found relative to the config file
mkdir ../tables_config
mv buildifier.tables ../tables_config/buildifier.tables
echo '{"tables": "buildifier.tables"}' > ../tables_config/buildifier.json
echo 'load(":f.bzl", "s1")' > BUILD
$buildifier --lint=warn --warnings=allowed-symbol-load-locations -config=../tables_config/buildifier.json BUILD 2> report || true
diff -u <(head -n 1 report_golden) report || die "$1: wrong console output for tables given in a config file in another directory"

# A path given by a flag is still relative to the working directory
echo '{}' > buildifier.tables
$buildifier --lint=warn --warnings=allowed-symbol-load-locations -config=../tables_config/buildifier.json -tables=buildifier.tables BUILD 2> report || true
diff -u /dev/null report || die "$1: -tables should override the config file and be relative to the working directory"

cd ../..

# Test that buildifier cannot write to symlinks pointing outside the workspace or directory
if [[ "$(uname -s)" == "Linux" ]]; then
# 1. Inside a workspace: symlink pointing outside the workspace should fail
mkdir -p test_dir/symlinks_ws/ws
mkdir -p test_dir/symlinks_ws/outside
touch test_dir/symlinks_ws/ws/WORKSPACE.bazel
UNFORMATTED="foo( b=2, a=1 )"
echo "$UNFORMATTED" > test_dir/symlinks_ws/outside/target.bzl
ln -s ../outside/target.bzl test_dir/symlinks_ws/ws/symlink_outside.bzl

ret=0
"$buildifier" test_dir/symlinks_ws/ws/symlink_outside.bzl 2> /dev/null || ret=$?
if [[ $ret -ne 3 ]]; then
  die "Symlink outside workspace: expected buildifier to exit with 3, actual: $ret"
fi
diff -u <(echo "$UNFORMATTED") test_dir/symlinks_ws/outside/target.bzl || die "Symlink outside workspace should not modify target file"

# Disabling symlink safety via flag should allow modifying target through symlink
"$buildifier" --disable_symlink_safety test_dir/symlinks_ws/ws/symlink_outside.bzl || die "Symlink outside workspace with --disable_symlink_safety: expected buildifier to succeed"
diff -u <(echo "$UNFORMATTED") test_dir/symlinks_ws/outside/target.bzl > /dev/null && die "Symlink outside workspace with --disable_symlink_safety: target file should be formatted"

# Disabling symlink safety via config file should allow modifying target through symlink
echo "$UNFORMATTED" > test_dir/symlinks_ws/outside/target.bzl
echo '{"disable_symlink_safety": true}' > test_dir/symlinks_ws/ws/.buildifier.json
"$buildifier" --config=test_dir/symlinks_ws/ws/.buildifier.json test_dir/symlinks_ws/ws/symlink_outside.bzl || die "Symlink outside workspace with .buildifier.json: expected buildifier to succeed"
diff -u <(echo "$UNFORMATTED") test_dir/symlinks_ws/outside/target.bzl > /dev/null && die "Symlink outside workspace with .buildifier.json: target file should be formatted"
rm -f test_dir/symlinks_ws/ws/.buildifier.json

# Symlink pointing inside the workspace should succeed
echo "$UNFORMATTED" > test_dir/symlinks_ws/ws/target_inside.bzl
ln -s target_inside.bzl test_dir/symlinks_ws/ws/symlink_inside.bzl
"$buildifier" test_dir/symlinks_ws/ws/symlink_inside.bzl || die "Symlink inside workspace: expected buildifier to succeed"
diff -u <(echo "$UNFORMATTED") test_dir/symlinks_ws/ws/target_inside.bzl > /dev/null && die "Symlink inside workspace: target file should be formatted"

# 2. Outside a workspace: symlink pointing outside the directory should fail
NOWS_DIR="${TEST_TMPDIR:-/tmp}/nowspace_test_$$"
mkdir -p "$NOWS_DIR/dir"
mkdir -p "$NOWS_DIR/outside"
echo "$UNFORMATTED" > "$NOWS_DIR/outside/target.bzl"
ln -s ../outside/target.bzl "$NOWS_DIR/dir/symlink_outside.bzl"

ret=0
"$buildifier" "$NOWS_DIR/dir/symlink_outside.bzl" 2> /dev/null || ret=$?
if [[ $ret -ne 3 ]]; then
  die "Symlink outside directory (no workspace): expected buildifier to exit with 3, actual: $ret"
fi
diff -u <(echo "$UNFORMATTED") "$NOWS_DIR/outside/target.bzl" || die "Symlink outside directory should not modify target file"

# Disabling symlink safety via flag should allow modifying target through symlink
"$buildifier" --disable_symlink_safety "$NOWS_DIR/dir/symlink_outside.bzl" || die "Symlink outside directory with --disable_symlink_safety: expected buildifier to succeed"
diff -u <(echo "$UNFORMATTED") "$NOWS_DIR/outside/target.bzl" > /dev/null && die "Symlink outside directory with --disable_symlink_safety: target file should be formatted"

# Symlink pointing inside the directory should succeed
echo "$UNFORMATTED" > "$NOWS_DIR/dir/target_inside.bzl"
ln -s target_inside.bzl "$NOWS_DIR/dir/symlink_inside.bzl"
"$buildifier" "$NOWS_DIR/dir/symlink_inside.bzl" || die "Symlink inside directory: expected buildifier to succeed"
diff -u <(echo "$UNFORMATTED") "$NOWS_DIR/dir/target_inside.bzl" > /dev/null && die "Symlink inside directory: target file should be formatted"

rm -rf "$NOWS_DIR"
fi

