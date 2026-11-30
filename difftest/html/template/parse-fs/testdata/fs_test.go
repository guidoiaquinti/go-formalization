package template

import (
	"errors"
	"io"
	"io/fs"
	"slices"
	"testing"
)

var goLeanGlobError = errors.New("go-lean glob error")

type goLeanGlobFS struct {
	patterns []string
	reads    []string
}

func (f *goLeanGlobFS) Open(string) (fs.File, error) {
	return nil, fs.ErrInvalid
}

func (f *goLeanGlobFS) Glob(pattern string) ([]string, error) {
	f.patterns = append(f.patterns, pattern)
	switch pattern {
	case "0":
		return []string{"a", "b"}, nil
	case "1":
		return []string{"b"}, nil
	case "2":
		return nil, nil
	default:
		return nil, goLeanGlobError
	}
}

func (f *goLeanGlobFS) ReadFile(name string) ([]byte, error) {
	f.reads = append(f.reads, name)
	return []byte(name), nil
}

func TestGoLeanParseFS(t *testing.T) {
	t.Run("helper", func(t *testing.T) { checkParseFS(t, 3, parseFS) })
	t.Run("method", func(t *testing.T) {
		checkParseFS(t, 3, func(root *Template, fsys fs.FS, patterns []string) (*Template, error) {
			return root.ParseFS(fsys, patterns...)
		})
	})
	t.Run("function", func(t *testing.T) {
		checkParseFS(t, 1, func(_ *Template, fsys fs.FS, patterns []string) (*Template, error) {
			return ParseFS(fsys, patterns...)
		})
	})
}

func checkParseFS(t *testing.T, receivers int, call func(*Template, fs.FS, []string) (*Template, error)) {
	t.Helper()
	for receiver := range receivers {
		var visit func([]string)
		visit = func(patterns []string) {
			var root *Template
			if receiver != 0 {
				root = Must(New("root").Parse("root"))
			}
			if receiver == 2 {
				if err := root.Execute(io.Discard, nil); err != nil {
					t.Fatal(err)
				}
			}
			var wantReads []string
			wantGlobs, wantError := patterns, ""
			for i, pattern := range patterns {
				switch pattern {
				case "0":
					wantReads = append(wantReads, "a", "b")
				case "1":
					wantReads = append(wantReads, "b")
				case "2", "3":
					wantGlobs = patterns[:i+1]
					wantError = "template: pattern matches no files: `2`"
					if pattern == "3" {
						wantError = goLeanGlobError.Error()
					}
				}
				if wantError != "" {
					break
				}
			}
			if wantError == "" {
				if receiver == 2 {
					wantError = "html/template: cannot Parse after Execute"
				} else if len(patterns) == 0 {
					wantError = "html/template: no files named in call to ParseFiles"
				}
			}
			if wantError != "" {
				wantReads = nil
			}
			f := new(goLeanGlobFS)
			got, err := call(root, f, patterns)
			if !slices.Equal(f.patterns, wantGlobs) || !slices.Equal(f.reads, wantReads) {
				t.Fatalf("receiver %d, patterns %v: globbed %v, read %v, want %v and %v",
					receiver, patterns, f.patterns, f.reads, wantGlobs, wantReads)
			}
			if wantError != "" {
				if got != nil || err == nil || err.Error() != wantError ||
					(wantError == goLeanGlobError.Error() && err != goLeanGlobError) {
					t.Fatalf("receiver %d, patterns %v: got %v, %v, want %q",
						receiver, patterns, got, err, wantError)
				}
			} else if err != nil || got == nil ||
				(root != nil && got != root) || (root == nil && got.Name() != wantReads[0]) {
				t.Fatalf("receiver %d, patterns %v: unexpected result %v, %v", receiver, patterns, got, err)
			}
			if len(patterns) < 3 {
				for _, pattern := range []string{"0", "1", "2", "3"} {
					visit(append(patterns, pattern))
				}
			}
		}
		visit(nil)
	}
}
