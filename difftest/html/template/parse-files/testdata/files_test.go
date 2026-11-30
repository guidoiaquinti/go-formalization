package template

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestGoLeanParseFiles(t *testing.T) {
	t.Run("helper", func(t *testing.T) {
		checkParseFiles(t, 3, parseFiles, true)
	})
	dir := t.TempDir()
	paths := map[string]string{
		"0": filepath.Join(dir, "first", "a"),
		"1": filepath.Join(dir, "last", "a"),
		"2": filepath.Join(dir, "x"),
		"3": filepath.Join(dir, "missing"),
		"b": filepath.Join(dir, "b"),
		"a": filepath.Join(dir, "first", "a"),
	}
	for key, contents := range map[string]string{"0": "A", "1": "B", "2": "{{", "b": "B"} {
		if err := os.MkdirAll(filepath.Dir(paths[key]), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(paths[key], []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	resolve := func(files []string) []string {
		names := make([]string, len(files))
		for i, file := range files {
			names[i] = paths[file]
		}
		return names
	}
	t.Run("method", func(t *testing.T) {
		checkParseFiles(t, 3, func(root *Template, _ fileReader, files ...string) (*Template, error) {
			return root.ParseFiles(resolve(files)...)
		}, false)
	})
	t.Run("function", func(t *testing.T) {
		checkParseFiles(t, 1, func(_ *Template, _ fileReader, files ...string) (*Template, error) {
			return ParseFiles(resolve(files)...)
		}, false)
	})
}

type fileReader = func(string) (string, []byte, error)

func checkParseFiles(t *testing.T, receivers int, call func(*Template, fileReader, ...string) (*Template, error), wrapsReader bool) {
	t.Helper()
	t.Run("distinct names", func(t *testing.T) {
		root, err := call(nil, func(path string) (string, []byte, error) {
			return path, []byte(strings.ToUpper(path)), nil
		}, "b", "a")
		if err != nil || root == nil || root.Name() != "b" {
			t.Fatalf("unexpected root %v, %v", root, err)
		}
		for _, name := range []string{"b", "a"} {
			var output strings.Builder
			if err := root.ExecuteTemplate(&output, name, nil); err != nil || output.String() != strings.ToUpper(name) {
				t.Fatalf("template %q: output %q, err %v", name, output.String(), err)
			}
		}
	})
	readError := errors.New("go-lean file read failed")
	for receiver := range receivers {
		var visit func([]string)
		visit = func(files []string) {
			var root *Template
			if receiver != 0 {
				root = Must(New("a").Parse("initial"))
			}
			if receiver == 2 {
				if err := root.Execute(io.Discard, nil); err != nil {
					t.Fatal(err)
				}
			}
			var reads []string
			read := func(file string) (string, []byte, error) {
				reads = append(reads, file)
				switch file {
				case "0":
					return "a", []byte("A"), nil
				case "1":
					return "a", []byte("B"), nil
				case "2":
					return "x", []byte("{{"), nil
				default:
					return "", nil, readError
				}
			}
			wantText, wantError := "initial", ""
			var wantReads []string
			switch {
			case receiver == 2:
				wantError = "html/template: cannot Parse after Execute"
			case len(files) == 0:
				wantError = "html/template: no files named in call to ParseFiles"
			default:
				for i, file := range files {
					wantReads = files[:i+1]
					switch file {
					case "0":
						wantText = "A"
					case "1":
						wantText = "B"
					case "2":
						wantError = "template: x:"
					case "3":
						wantError = readError.Error()
					}
					if wantError != "" {
						break
					}
				}
			}
			got, err := call(root, read, files...)
			if wrapsReader && !slices.Equal(reads, wantReads) {
				t.Fatalf("receiver %d, files %v: reads %v, want %v", receiver, files, reads, wantReads)
			}
			switch {
			case wantError == "":
				if err != nil || got == nil || got.Name() != "a" || (root != nil && got != root) {
					t.Fatalf("receiver %d, files %v: unexpected %v, %v", receiver, files, got, err)
				}
			case wantError == readError.Error():
				expected := err == readError
				if !wrapsReader {
					expected = errors.Is(err, os.ErrNotExist)
				}
				if got != nil || !expected {
					t.Fatalf("files %v: got %v, %v, want read error", files, got, err)
				}
			case wantError == "template: x:":
				if got != nil || err == nil || !strings.HasPrefix(err.Error(), wantError) {
					t.Fatalf("files %v: got %v, %v, want parse error", files, got, err)
				}
			default:
				if got != nil || err == nil || err.Error() != wantError {
					t.Fatalf("files %v: got %v, %v, want %q", files, got, err, wantError)
				}
			}
			if root == nil {
				root = got
			}
			if root != nil {
				var output strings.Builder
				if err := root.Execute(&output, nil); err != nil || output.String() != wantText {
					t.Fatalf("receiver %d, files %v: output %q, err %v, want %q",
						receiver, files, output.String(), err, wantText)
				}
			}
			if len(files) < 3 {
				for _, file := range []string{"0", "1", "2", "3"} {
					visit(append(files, file))
				}
			}
		}
		visit(nil)
	}
}
