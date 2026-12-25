/*
 * Copyright 2020 Google LLC
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     https://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package labels

import (
	"testing"
)

var parseLabelTests = []struct {
	in        string
	repo      string
	pkg       string
	target    string
	canonical bool
}{
	{"//devtools/buildozer:rule", "", "devtools/buildozer", "rule", false},
	{"devtools/buildozer:rule", "", "devtools/buildozer", "rule", false},
	{"//devtools/buildozer", "", "devtools/buildozer", "buildozer", false},
	{"//base", "", "base", "base", false},
	{"//base:", "", "base", "base", false},
	{"@r//devtools/buildozer:rule", "r", "devtools/buildozer", "rule", false},
	{"@r//devtools/buildozer", "r", "devtools/buildozer", "buildozer", false},
	{"@r//base", "r", "base", "base", false},
	{"@r//base:", "r", "base", "base", false},
	{"@foo", "foo", "", "foo", false},
	{"@@r//devtools/buildozer:rule", "r", "devtools/buildozer", "rule", true},
	{"@@r//devtools/buildozer", "r", "devtools/buildozer", "buildozer", true},
	{"@@r//base", "r", "base", "base", true},
	{"@@r//base:", "r", "base", "base", true},
	{"@@foo", "foo", "", "foo", true},
	{"@@foo//:foo", "foo", "", "foo", true},
	{"@@//devtools/buildozer:rule", "", "devtools/buildozer", "rule", true},
	{":label", "", "", "label", false},
	{"label", "", "", "label", false},
	{"/abs/path/to/WORKSPACE:rule", "", "/abs/path/to/WORKSPACE", "rule", false},
}

func TestParseLabel(t *testing.T) {
	for i, tt := range parseLabelTests {
		l := Parse(tt.in)
		if l.Repository != tt.repo || l.Package != tt.pkg || l.Target != tt.target || l.Canonical != tt.canonical {
			t.Errorf("%d. Parse(%q) => (%q, %q, %q, %v), want (%q, %q, %q, %v)",
				i, tt.in, l.Repository, l.Package, l.Target, l.Canonical, tt.repo, tt.pkg, tt.target, tt.canonical)
		}
	}
}

var shortenLabelTests = []struct {
	in     string
	pkg    string
	result string
}{
	{"//devtools/buildozer:rule", "devtools/buildozer", ":rule"},
	{"@//devtools/buildozer:rule", "devtools/buildozer", ":rule"},
	{"//devtools/buildozer:rule", "devtools", "//devtools/buildozer:rule"},
	{"//base:rule", "devtools", "//base:rule"},
	{"//base:base", "devtools", "//base"},
	{"//base", "base", ":base"},
	{"//devtools/buildozer:buildozer", "", "//devtools/buildozer"},
	{"@r//devtools/buildozer:buildozer", "devtools/buildozer", "@r//devtools/buildozer"},
	{"@r//devtools/buildozer", "devtools/buildozer", "@r//devtools/buildozer"},
	{"@r//devtools", "devtools", "@r//devtools"},
	{"@r:rule", "", "@r:rule"},
	{"@r", "", "@r"},
	{"@foo//:foo", "", "@foo"},
	{"@foo//devtools:foo", "", "@foo//devtools:foo"},
	{"@foo//devtools:foo", "devtools", "@foo//devtools:foo"},
	{"@foo//foo:foo", "", "@foo//foo"},
	{"@@r//devtools/buildozer:rule", "devtools/buildozer", "@@r//devtools/buildozer:rule"},
	{"@@r//devtools/buildozer:buildozer", "devtools/buildozer", "@@r//devtools/buildozer"},
	{"@@r//devtools/buildozer", "devtools/buildozer", "@@r//devtools/buildozer"},
	{"@@r:rule", "", "@@r:rule"},
	{"@@r", "", "@@r"},
	{"@@foo//:foo", "", "@@foo"},
	{"@@//devtools/buildozer:rule", "devtools/buildozer", "@@//devtools/buildozer:rule"},
	{":local", "", ":local"},
	{"something else", "", "something else"},
	{"/path/to/file", "path/to", "/path/to/file"},
	{"\"//baz\"", "", "\"//baz\""},
}

func TestShortenLabel(t *testing.T) {
	for i, tt := range shortenLabelTests {
		result := Shorten(tt.in, tt.pkg)
		if result != tt.result {
			t.Errorf("%d. Shorten(%q, %q) => %q, want %q",
				i, tt.in, tt.pkg, result, tt.result)
		}
	}
}

var labelsEqualTests = []struct {
	label1   string
	label2   string
	pkg      string
	expected bool
}{
	{"//devtools/buildozer:rule", "rule", "devtools/buildozer", true},
	{"//devtools/buildozer:rule", "rule:jar", "devtools", false},
	{"@@foo//bar:baz", "@@foo//bar:baz", "pkg", true},
	{"@@foo//bar:baz", "@foo//bar:baz", "pkg", false},
	{"@@foo", "@@foo//:foo", "pkg", true},
	{"@@foo", "@foo", "pkg", false},
	{"@@//pkg:a", "//pkg:a", "pkg", false},
	{"@@//pkg:a", ":a", "pkg", false},
	{"@//pkg:a", ":a", "pkg", true},
}

func TestLabelsEqual(t *testing.T) {
	for i, tt := range labelsEqualTests {
		if got := Equal(tt.label1, tt.label2, tt.pkg); got != tt.expected {
			t.Errorf("%d. Equal(%q, %q, %q) => %v, want %v",
				i, tt.label1, tt.label2, tt.pkg, got, tt.expected)
		}
	}
}
