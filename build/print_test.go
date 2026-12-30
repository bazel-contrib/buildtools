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

package build

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/bazel-contrib/buildtools/v10/tables"
	"github.com/bazel-contrib/buildtools/v10/testutils"
)

// List of test files that have irreversible changes (e.g. if a list is sorted only for Bzl,
// the tests TestPrintBuildAsBzl and TestPrintBzlAsBuild will fail as the list will not be
// un-sorted by formatting it in the reverse order).
var hasIrreversibleChanges = map[string]bool{
	"testdata/077": true,
}

// exists reports whether the named file exists.
func exists(name string) bool {
	_, err := os.Stat(name)
	return err == nil
}

// setFlags sets flags based on the test file name (except the --type flag)
func setFlags(file string) func() {
	if strings.Contains(file, ".stripslashes.") {
		tables.StripLabelLeadingSlashes = true
	}
	// Test file 050 tests the ShortenAbsoluteLabelsToRelative behavior, all other tests assume that ShortenAbsoluteLabelsToRelative is false.
	if strings.Contains(file, string(os.PathSeparator)+"050.") {
		tables.ShortenAbsoluteLabelsToRelative = true
	}
	return func() {
		tables.StripLabelLeadingSlashes = false
		tables.ShortenAbsoluteLabelsToRelative = false
	}
}

func testIdempotence(t *testing.T, file string, fileType FileType) {
	defer setFlags(file)()
	testPrint(t, file, file, fileType)
}

func testFormat(t *testing.T, input, output string, fileType FileType) {
	defer setFlags(output)()
	testPrint(t, input, output, fileType)
}

// Test that reading and then writing the golden files
// does not change their output.
func TestPrintGolden(t *testing.T) {
	outs, chdir := findTests(t, ".golden")
	defer chdir()

	// Run the tests with --type=build
	for _, out := range outs {
		if !strings.HasSuffix(out, ".build.golden") {
			continue
		}
		testIdempotence(t, out, TypeBuild)
	}

	// Run the same tests with --type=bzl
	for _, out := range outs {
		if !strings.HasSuffix(out, ".bzl.golden") {
			continue
		}
		testIdempotence(t, out, TypeBzl)
	}
}

// Test that formatting the input files produces the golden files.
func TestPrintRewrite(t *testing.T) {
	ins, chdir := findTests(t, ".in")
	defer chdir()
	for _, in := range ins {
		prefix := in[:len(in)-len(".in")]

		if out := prefix + ".golden"; exists(out) {
			// Tests with a single .golden suffix test that build, bzl and default
			// all result in same output.
			testFormat(t, in, out, TypeDefault)
			testFormat(t, in, out, TypeBzl)
			testFormat(t, in, out, TypeBuild)
		}
		if out := prefix + ".default.golden"; exists(out) {
			testFormat(t, in, out, TypeDefault)
		}
		if out := prefix + ".bzl.golden"; exists(out) {
			testFormat(t, in, out, TypeBzl)
		}
		if out := prefix + ".build.golden"; exists(out) {
			testFormat(t, in, out, TypeBuild)
		}
		if out := prefix + ".stripslashes.golden"; exists(out) {
			// Stripslashes in BUILD mode only.
			testFormat(t, in, out, TypeBuild)
		}
	}
}

// Test that attempting to format an incorrect file throws a syntax error
func TestSyntaxError(t *testing.T) {
	ins, chdir := findTests(t, ".error")
	defer chdir()
	parsers := map[string]func(string, []byte) (*File, error){
		"bzl":     ParseBzl,
		"default": ParseDefault,
	}

	for _, in := range ins {
		data, err := os.ReadFile(in)
		if err != nil {
			t.Error(err)
			return
		}

		for name, parser := range parsers {
			_, err := parser(in, data)
			if err == nil {
				t.Errorf("Expected a syntax error for %q (type %q)", in, name)
				return
			}
		}
	}
}

// Test that golden files for the build mode aren't modified if reformatted in bzl mode
func TestPrintBuildAsBzl(t *testing.T) {
	ins, chdir := findTests(t, ".in")
	defer chdir()
	for _, in := range ins {
		prefix := in[:len(in)-len(".in")]
		if hasIrreversibleChanges[prefix] {
			continue
		}
		outBuild := prefix + ".build.golden"
		if !exists(outBuild) {
			continue
		}
		testIdempotence(t, outBuild, TypeBzl|TypeDefault)
	}
}

// Test that golden files for the bzl become golden files for the build mode after reformatting
// in the build mode
func TestPrintBzlAsBuild(t *testing.T) {
	ins, chdir := findTests(t, ".in")
	defer chdir()
	for _, in := range ins {
		prefix := in[:len(in)-len(".in")]
		if hasIrreversibleChanges[prefix] {
			continue
		}
		outBuild := prefix + ".build.golden"
		outBzl := prefix + ".bzl.golden"
		if !exists(outBuild) {
			continue
		}
		testFormat(t, outBzl, outBuild, TypeBuild)
	}
}

// findTests finds all files of the passed suffix in the build/testdata directory.
// It changes the working directory to be the directory containing the `testdata` directory,
// and returns a function to call to change back to the current directory.
// This allows tests to assert on alias finding between absolute and relative labels.
func findTests(t *testing.T, suffix string) ([]string, func()) {
	return testutils.FindTests(t, "build", "testdata/*"+suffix)
}

// testPrint is a helper for testing the printer.
// It reads the file named in, reformats it, and compares
// the result to the file named out.
func testPrint(t *testing.T, in, out string, fileType FileType) {
	data, err := os.ReadFile(in)
	if err != nil {
		t.Error(err)
		return
	}

	golden, err := os.ReadFile(out)
	if err != nil {
		t.Error(err)
		return
	}

	base := "testdata/" + filepath.Base(in)
	parsers := make(map[string]func(string, []byte) (*File, error))
	if (fileType & TypeBzl) != 0 {
		parsers["bzl"] = ParseBzl
	}
	if (fileType & TypeBuild) != 0 {
		parsers["build"] = ParseBuild
	}
	if (fileType & TypeDefault) != 0 {
		parsers["default"] = ParseDefault
	}

	for name, parser := range parsers {
		file, err := parser(base, data)
		if err != nil {
			t.Error(err)
			return
		}

		ndata := Format(file)

		if !bytes.Equal(ndata, golden) {
			t.Errorf("formatted %s with parser %s incorrectly: diff shows -%s, +ours", base, name, filepath.Base(out))
			testutils.Tdiff(t, golden, ndata)
			return
		}
	}
}

// Test that when files in the testdata directory are parsed
// and printed and parsed again, we get the same parse tree
// both times.
func TestPrintParse(t *testing.T) {
	outs, chdir := findTests(t, "")
	defer chdir()
	for _, out := range outs {
		if strings.HasSuffix(out, ".error") {
			// Incorrect starlark file, skip
			continue
		}

		data, err := os.ReadFile(out)
		if err != nil {
			t.Error(err)
			continue
		}

		base := "testdata/" + filepath.Base(out)
		f, err := Parse(base, data)
		if err != nil {
			t.Errorf("parsing original: %v", err)
		}

		ndata := FormatWithoutRewriting(f)

		f2, err := Parse(base, ndata)
		if err != nil {
			t.Errorf("parsing reformatted: %v", err)
		}

		eq := eqchecker{file: base}
		if err := eq.check(f, f2); err != nil {
			t.Errorf("not equal: %v", err)
		}
	}
}

// Test that sequences created in code and then written to file
// are properly formatted.
func TestPrintNewSequences(t *testing.T) {
	outs, chdir := findTests(t, "064.*")
	defer chdir()
	for _, out := range outs {
		golden, err := os.ReadFile(out)
		if err != nil {
			t.Error(err)
			return
		}

		var fileTypes []FileType
		if strings.HasSuffix(out, "build.golden") {
			fileTypes = []FileType{TypeBuild}
		} else {
			fileTypes = []FileType{TypeBzl, TypeDefault}
		}

		newSequences := []Expr{
			&CallExpr{
				X: &Ident{Name: "foo"},
				List: []Expr{
					&LiteralExpr{
						Token: "a",
					},
					&LiteralExpr{
						Token: "b",
					},
				},
			},
			&CallExpr{
				X: &Ident{Name: "foo"},
				List: []Expr{
					&LiteralExpr{
						Token: "a",
					},
					&LiteralExpr{
						Token: "b",
					},
				},
				ForceMultiLine: true,
			},
			&CallExpr{
				X: &Ident{Name: "foo"},
				List: []Expr{
					&LiteralExpr{
						Token: "a",
					},
				},
			},
			&CallExpr{
				X: &Ident{Name: "foo"},
				List: []Expr{
					&LiteralExpr{
						Token: "a",
					},
					&CallExpr{
						X: &Ident{Name: "bar"},
						List: []Expr{
							&LiteralExpr{
								Token: "a",
							},
							&LiteralExpr{
								Token: "b",
							},
						},
					},
				},
				ForceMultiLine: true,
			},
			&DefStmt{
				Name: "foo",
				Function: Function{
					Body: []Expr{
						&CallExpr{
							X: &Ident{Name: "foo"},
							List: []Expr{
								&LiteralExpr{
									Token: "a",
								},
								&LiteralExpr{
									Token: "b",
								},
							},
						},
					},
				},
			},
			&DefStmt{
				Name: "foo",
				Function: Function{
					Body: []Expr{
						&CallExpr{
							X: &Ident{Name: "foo"},
							List: []Expr{
								&LiteralExpr{
									Token: "a",
								},
								&LiteralExpr{
									Token: "b",
								},
							},
							ForceMultiLine: true,
						},
					},
				},
			},
		}

		for _, fileType := range fileTypes {
			file := &File{
				Type: fileType,
				Stmt: newSequences,
			}

			ndata := Format(file)

			if !bytes.Equal(ndata, golden) {
				t.Errorf("formatted file incorrectly: diff shows -%s, +ours", filepath.Base(out))
				testutils.Tdiff(t, golden, ndata)
				return
			}
		}
	}
}

// An eqchecker holds state for checking the equality of two parse trees.
type eqchecker struct {
	file string
	pos  Position
}

// errorf returns an error described by the printf-style format and arguments,
// inserting the current file position before the error text.
func (eq *eqchecker) errorf(format string, args ...interface{}) error {
	return fmt.Errorf("%s:%d: %s", eq.file, eq.pos.Line,
		fmt.Sprintf(format, args...))
}

// check checks that v and w represent the same parse tree.
// If not, it returns an error describing the first difference.
func (eq *eqchecker) check(v, w interface{}) error {
	return eq.checkValue(reflect.ValueOf(v), reflect.ValueOf(w))
}

var (
	posType        = reflect.TypeOf(Position{})
	commentsType   = reflect.TypeOf(Comments{})
	parenType      = reflect.TypeOf((*ParenExpr)(nil))
	stringExprType = reflect.TypeOf(StringExpr{})
)

// checkValue checks that v and w represent the same parse tree.
// If not, it returns an error describing the first difference.
func (eq *eqchecker) checkValue(v, w reflect.Value) error {
	// inner returns the innermost expression for v.
	// If v is a parenthesized expression (X) it returns x.
	// if v is a non-nil interface value, it returns the concrete
	// value in the interface.
	inner := func(v reflect.Value) reflect.Value {
		for v.IsValid() {
			if v.Type() == parenType {
				v = v.Elem().FieldByName("X")
				continue
			}
			if v.Kind() == reflect.Interface && !v.IsNil() {
				v = v.Elem()
				continue
			}
			break
		}
		return v
	}

	v = inner(v)
	w = inner(w)

	if v.Kind() != w.Kind() {
		return eq.errorf("%s became %s", v.Kind(), w.Kind())
	}

	// There is nothing to compare for zero values, so exit early.
	if !v.IsValid() {
		return nil
	}

	if v.Type() != w.Type() {
		return eq.errorf("%s became %s", v.Type(), w.Type())
	}

	if p, ok := v.Interface().(Expr); ok {
		eq.pos, _ = p.Span()
	}

	switch v.Kind() {
	default:
		return eq.errorf("unexpected type %s", v.Type())

	case reflect.Bool, reflect.Int, reflect.String:
		vi := v.Interface()
		wi := w.Interface()
		if vi != wi {
			return eq.errorf("%v became %v", vi, wi)
		}

	case reflect.Slice:
		vl := v.Len()
		wl := w.Len()
		for i := 0; i < vl || i < wl; i++ {
			if i >= vl {
				return eq.errorf("unexpected %s", w.Index(i).Type())
			}
			if i >= wl {
				return eq.errorf("missing %s", v.Index(i).Type())
			}
			if err := eq.checkValue(v.Index(i), w.Index(i)); err != nil {
				return err
			}
		}

	case reflect.Struct:
		// Fields in struct must match.
		t := v.Type()
		n := t.NumField()
		for i := 0; i < n; i++ {
			tf := t.Field(i)
			switch {
			default:
				if err := eq.checkValue(v.Field(i), w.Field(i)); err != nil {
					return err
				}

			case tf.Type == posType: // ignore positions
			case tf.Type == commentsType: // ignore comment assignment
			case tf.Name == "MultiLine": // ignore multiline setting
			case tf.Name == "LineBreak": // ignore line break setting
			case t == stringExprType && tf.Name == "Token": // ignore raw string token
			}
		}

	case reflect.Ptr, reflect.Interface:
		if v.IsNil() != w.IsNil() {
			if v.IsNil() {
				return eq.errorf("unexpected %s", w.Elem().Type())
			}
			return eq.errorf("missing %s", v.Elem().Type())
		}
		if err := eq.checkValue(v.Elem(), w.Elem()); err != nil {
			return err
		}
	}
	return nil
}

// TestPrintDefParameterAndHeaderComments checks that comments on the final
// parameter and comments on the function header remain distinct after
// formatting and reparsing.
func TestPrintDefParameterAndHeaderComments(t *testing.T) {
	for _, param := range []string{"x", "x = None", "x: int", "x: int = 0", "*args", "**kwargs"} {
		for _, returnType := range []string{"", " -> int"} {
			for _, headerComment := range []string{"", "  # header"} {
				for _, beforeParam := range []string{"", "\n    "} {
					input := "def f(" + beforeParam + param + ",  # @unused\n)" + returnType + ":" + headerComment + "\n    pass\n"
					want := "def f(\n        " + param + ",  # @unused\n)" + returnType + ":" + headerComment + "\n    pass\n"
					t.Run(input, func(t *testing.T) {
						f, err := ParseBzl("test.bzl", []byte(input))
						if err != nil {
							t.Fatal(err)
						}
						got := Format(f)
						if string(got) != want {
							testutils.Tdiff(t, []byte(want), got)
						}

						// Formatting must not turn a parameter comment into a header comment.
						reparsed, err := ParseBzl("test.bzl", got)
						if err != nil {
							t.Fatal(err)
						}
						def := reparsed.Stmt[0].(*DefStmt)
						if comments := def.Params[0].Comment().Suffix; len(comments) != 1 || comments[0].Token != "# @unused" {
							t.Errorf("parameter suffix comments = %v, want # @unused", comments)
						}
						comments := def.ColonPos.Comment().Suffix
						if headerComment == "" && len(comments) != 0 {
							t.Errorf("unexpected header suffix comments: %v", comments)
						} else if headerComment != "" && (len(comments) != 1 || comments[0].Token != "# header") {
							t.Errorf("header suffix comments = %v, want # header", comments)
						}
						if reformatted := Format(reparsed); !bytes.Equal(got, reformatted) {
							t.Error("formatting is not idempotent")
							testutils.Tdiff(t, got, reformatted)
						}
					})
				}
			}
		}
	}
}

func TestPrintDefWithGeneratedParameter(t *testing.T) {
	f, err := ParseBzl("test.bzl", []byte("def f(\n        x,\n):\n    pass\n"))
	if err != nil {
		t.Fatal(err)
	}
	def := f.Stmt[0].(*DefStmt)
	def.Params = append(def.Params, &Ident{Name: "y"})
	want := []byte("def f(\n        x,\n        y,\n):\n    pass\n")
	if got := Format(f); !bytes.Equal(got, want) {
		testutils.Tdiff(t, want, got)
	}
}

func TestPrintSkipsNilListElements(t *testing.T) {
	const want = "f(\n    a,\n    b,\n    c,\n)\n"
	a, b, c := &Ident{Name: "a"}, &Ident{Name: "b"}, &Ident{Name: "c"}
	for _, list := range [][]Expr{
		{a, b, c},
		{nil, a, b, c},
		{a, nil, b, c},
		{a, b, c, nil},
		{nil, a, nil, b, nil, c, nil},
	} {
		call := &CallExpr{X: &Ident{Name: "f"}, List: list}
		orig := append([]Expr(nil), list...)
		got := Format(&File{Type: TypeBuild, Stmt: []Expr{call}})
		if string(got) != want {
			testutils.Tdiff(t, []byte(want), got)
		}
		if !reflect.DeepEqual(call.List, orig) {
			t.Errorf("Format modified the call arguments: got %v, want %v", call.List, orig)
		}
	}
}

func TestPrintEmptyDef(t *testing.T) {
	const body = "\n    pass\n"
	for _, tc := range []struct{ input, want string }{
		{"def f(\n):", "def f():"},
		{"def f[T](\n):", "def f[T]():  # type parameters"},
	} {
		f, err := ParseBzl("test.bzl", []byte(tc.input+body))
		if err != nil {
			t.Fatal(err)
		}
		if params := f.Stmt[0].(*DefStmt).TypeParams; params != nil {
			params.Comment().Suffix = []Comment{{Token: "# type parameters"}}
		}
		want := []byte(tc.want + body)
		if got := Format(f); !bytes.Equal(got, want) {
			testutils.Tdiff(t, want, got)
		}
	}
}

// TestPrintMultipleEndOfLineComments checks that when the last parameter
// carries more than one end-of-line comment, the additional comments are
// aligned with the parameter rather than with the closing parenthesis, so that
// formatting is idempotent.
func TestPrintMultipleEndOfLineComments(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{
			input: "def f(x: # type\n int # param\n):\n    pass\n",
			want:  "def f(\n        x: int,  # type\n        # param\n):\n    pass\n",
		},
	}
	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			f, err := ParseBzl("test.bzl", []byte(tc.input))
			if err != nil {
				t.Fatal(err)
			}
			got := Format(f)
			if string(got) != tc.want {
				testutils.Tdiff(t, []byte(tc.want), got)
			}
			reparsed, err := ParseBzl("test.bzl", got)
			if err != nil {
				t.Fatal(err)
			}
			if reformatted := Format(reparsed); !bytes.Equal(got, reformatted) {
				t.Error("formatting is not idempotent")
				testutils.Tdiff(t, got, reformatted)
			}
		})
	}
}

func TestPrintTypeExprForceMultiLine(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "multiline type application",
			input: `type T = list[
    int,
    str
]
`,
			want: `type T = list[
    int,
    str
]
`,
		},
		{
			name: "multiline type application with comments",
			input: `x: list[
    # comment 1
    int,
    # comment 2
    str
    # comment 3
] = [123, "four"]
`,
			want: `x: list[
    # comment 1
    int,
    # comment 2
    str
    # comment 3
] = [123, "four"]
`,
		},
		{
			name: "multiline type list in compact type application",
			input: `type T = Callable[[
    int,
    str,
], int]
`,
			want: `type T = Callable[[
    int,
    str,
], int]
`,
		},
		{
			name: "multiline type dict in compact type application",
			input: `type NumericResult = struct[{
    "name": str,
    "data": Sequence[_Numeric] | None,
}, ...]
`,
			want: `type NumericResult = struct[{
    "name": str,
    "data": Sequence[_Numeric] | None,
}, ...]
`,
		},
		{
			name: "multiline type dict in non-compact type application",
			input: `type T = struct[
    {
        "a": int,
        "b": str,
    },
    ...
]
`,
			want: `type T = struct[
    {
        "a": int,
        "b": str,
    },
    ...
]
`,
		},
		{
			name:  "dotted type name",
			input: "type T = typing.Sequence\n",
			want:  "type T = typing.Sequence\n",
		},
		{
			name:  "dotted type name in type application",
			input: "type T = typing.Sequence[int]\n",
			want:  "type T = typing.Sequence[int]\n",
		},
		{
			name:  "multi-dotted type name in type application",
			input: "type T = a.b.c.D[int, str]\n",
			want:  "type T = a.b.c.D[int, str]\n",
		},
		{
			name:  "nested dotted type names",
			input: "type T = typing.Mapping[str, typing.Sequence[int]]\n",
			want:  "type T = typing.Mapping[str, typing.Sequence[int]]\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, err := Parse("test.bzl", []byte(tt.input))
			if err != nil {
				t.Fatalf("Parse failed: %v", err)
			}
			got := string(Format(f))
			if got != tt.want {
				t.Errorf("Format() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRemoveParensNumericDotReceiver(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"x = (1).real\n", "x = (1).real\n"},
		{"x = ((1)).real\n", "x = (1).real\n"},
		{"x = (0x1).real\n", "x = (0x1).real\n"},
		{"x = (1e5).real\n", "x = (1e5).real\n"},
		{"x = (1.).real\n", "x = (1.).real\n"},
		{"x = (1.0).real\n", "x = (1.0).real\n"},
		{"x = ((a)).real\n", "x = a.real\n"},
		{"x = ((1))\n", "x = 1\n"},
	}

	for _, tt := range tests {
		t.Run(strings.TrimSpace(tt.input), func(t *testing.T) {
			f, err := ParseBuild("BUILD", []byte(tt.input))
			if err != nil {
				t.Fatalf("ParseBuild(%q) failed: %v", tt.input, err)
			}
			got := string(Format(f))
			if got != tt.want {
				t.Errorf("Format(%q) = %q, want %q", tt.input, got, tt.want)
			}
			if _, err := ParseBuild("BUILD", []byte(got)); err != nil {
				t.Errorf("formatted output %q failed to re-parse: %v", got, err)
			}
		})
	}
}
