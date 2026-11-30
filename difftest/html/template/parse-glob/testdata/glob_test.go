package template

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGoLeanParseGlob(t *testing.T) {
	receivers := []string{"nil", "fresh", "executed"}
	t.Run("helper", func(t *testing.T) { checkParseGlob(t, receivers, parseGlob) })
	t.Run("method", func(t *testing.T) { checkParseGlob(t, receivers, (*Template).ParseGlob) })
	t.Run("function", func(t *testing.T) {
		checkParseGlob(t, receivers[:1], func(_ *Template, pattern string) (*Template, error) {
			return ParseGlob(pattern)
		})
	})
}

func checkParseGlob(t *testing.T, receivers []string, call func(*Template, string) (*Template, error)) {
	t.Helper()
	dir := t.TempDir()
	for name, content := range map[string]string{
		"a": "A", "b": "B", "bad": "{{",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, receiver := range receivers {
		for _, pattern := range []string{"[", "missing*", "a", "[ab]", "bad", "sub"} {
			t.Run(receiver+"/"+pattern, func(t *testing.T) {
				var tmpl *Template
				if receiver != "nil" {
					tmpl = Must(New("root").Parse("root"))
				}
				if receiver == "executed" {
					if err := tmpl.Execute(io.Discard, nil); err != nil {
						t.Fatal(err)
					}
				}
				path := filepath.Join(dir, pattern)
				got, err := call(tmpl, path)
				switch {
				case receiver == "executed":
					if got != nil || err == nil || err.Error() != "html/template: cannot Parse after Execute" {
						t.Fatalf("executed receiver: %v, %v", got, err)
					}
				case pattern == "[":
					if got != nil || !errors.Is(err, filepath.ErrBadPattern) {
						t.Fatalf("bad pattern: %v, %v", got, err)
					}
				case pattern == "missing*":
					if got != nil || err == nil || err.Error() != fmt.Sprintf("html/template: pattern matches no files: %#q", path) {
						t.Fatalf("no matches: %v, %v", got, err)
					}
				case pattern == "bad":
					if got != nil || err == nil || !strings.HasPrefix(err.Error(), "template: bad:") {
						t.Fatalf("parse failure: %v, %v", got, err)
					}
				case pattern == "sub":
					var pathErr *os.PathError
					if got != nil || !errors.As(err, &pathErr) || pathErr.Path != path {
						t.Fatalf("read failure: %v, %v", got, err)
					}
				default:
					if err != nil || got == nil {
						t.Fatalf("success: %v, %v", got, err)
					}
					if (tmpl == nil && got.Name() != "a") || (tmpl != nil && got != tmpl) {
						t.Fatalf("wrong returned template: %q", got.Name())
					}
					names := "a"
					if pattern == "[ab]" {
						names = "ab"
					} else if got.Lookup("b") != nil {
						t.Fatal("unmatched b was parsed")
					}
					for _, name := range names {
						var output strings.Builder
						if err := got.ExecuteTemplate(&output, string(name), nil); err != nil || output.String() != strings.ToUpper(string(name)) {
							t.Fatalf("rendering %c: %q, %v", name, output.String(), err)
						}
					}
				}
			})
		}
	}
}
