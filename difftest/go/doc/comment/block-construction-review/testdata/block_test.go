package comment

import (
	"slices"
	"testing"
)

func TestGoLeanDocBlockReview(t *testing.T) {
	t.Run("name and package lookup", func(t *testing.T) {
		for _, test := range []struct {
			input, before, name string
			ok                  bool
		}{
			{"Thing", "", "Thing", true},
			{"example.org/pkg.T.Method", "example.org/pkg.T", "Method", true},
			{"pkg.Ω", "pkg", "Ω", true},
			{"pkg.lowercase", "pkg.lowercase", "", false},
			{"pkg.T.", "pkg.T.", "", false},
		} {
			before, name, ok := splitDocName(test.input)
			if before != test.before || name != test.name || ok != test.ok {
				t.Errorf("splitDocName(%q) = (%q, %q, %t)", test.input, before, name, ok)
			}
		}

		calls := 0
		d := &parseDoc{Parser: &Parser{LookupPackage: func(name string) (string, bool) {
			calls++
			if name == "math" {
				return "example.org/replacement", true
			}
			if name == "self" {
				return "", true
			}
			return "ignored", false
		}}}
		for _, test := range []struct {
			input, path string
			ok          bool
			calls       int
		}{
			{"net/http", "net/http", true, 0},
			{"net//http", "", false, 0},
			{"math", "example.org/replacement", true, 1},
			{"self", "", true, 2},
			{"bytes", "bytes", true, 3},
			{"unknownfixture", "", false, 4},
		} {
			path, ok := d.lookupPkg(test.input)
			if path != test.path || ok != test.ok || calls != test.calls {
				t.Errorf("lookupPkg(%q) = (%q, %t), callback calls %d", test.input, path, ok, calls)
			}
		}
	})

	t.Run("heading and code", func(t *testing.T) {
		context := []string{"", "Title", "", "Following paragraph"}
		for _, test := range []struct {
			line string
			want bool
		}{
			{"Ωmega 2", true},
			{"Go's Tools", true},
			{"Go.Tools", true},
			{"Go. Tools", false},
			{"Go're Tools", false},
			{"Go: Tools", false},
			{"lowercase", false},
		} {
			if got := isOldHeading(test.line, context, 1); got != test.want {
				t.Errorf("isOldHeading(%q) = %t, want %t", test.line, got, test.want)
			}
		}
		context[3] = "\tIndented"
		if isOldHeading("Title", context, 1) {
			t.Error("old heading before indented content was accepted")
		}

		var d *parseDoc
		if got := d.oldHeading("\tGo Tools\u00a0").(*Heading).Text; !slices.Equal(got, []Text{Plain("Go Tools")}) {
			t.Errorf("oldHeading = %#v", got)
		}
		if got := d.heading("#\tGo Tools\u00a0").(*Heading).Text; !slices.Equal(got, []Text{Plain("Go Tools")}) {
			t.Errorf("heading = %#v", got)
		}
		lines := []string{"", "\ta", "\t ", "\tb", ""}
		if got := d.code(lines).Text; got != "a\n\nb\n" || lines[1] != "\ta" {
			t.Errorf("code = %q, input = %#v", got, lines)
		}
		if got := d.code(nil).Text; got != "" {
			t.Errorf("empty code = %q", got)
		}
	})
}
