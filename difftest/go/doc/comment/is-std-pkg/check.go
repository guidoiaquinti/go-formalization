package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func readPinnedPaths() []string {
	file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(runtime.GOROOT(), "src", "go", "doc", "comment", "std.go"), nil, 0)
	if err != nil {
		log.Fatal(err)
	}
	for spec := range ast.Preorder(file) {
		value, ok := spec.(*ast.ValueSpec)
		if !ok || len(value.Names) != 1 || value.Names[0].Name != "stdPkgs" {
			continue
		}
		table, ok := value.Values[0].(*ast.CompositeLit)
		if !ok {
			log.Fatal("stdPkgs is not a composite literal")
		}
		var paths []string
		for _, element := range table.Elts {
			literal, ok := element.(*ast.BasicLit)
			if !ok || literal.Kind != token.STRING {
				log.Fatal("stdPkgs entry is not a string literal")
			}
			path, err := strconv.Unquote(literal.Value)
			if err != nil {
				log.Fatal(err)
			}
			paths = append(paths, path)
		}
		if len(paths) != 41 || !slices.IsSorted(paths) {
			log.Fatalf("unexpected pinned stdPkgs list: %q", paths)
		}
		return paths
	}
	log.Fatal("stdPkgs declaration missing")
	return nil
}

func run() error {
	paths := readPinnedPaths()
	members := make(map[string]bool, len(paths))
	for _, path := range paths {
		if path == "" || strings.Contains(path, "/") || members[path] {
			log.Fatalf("unexpected pinned stdPkgs entry: %q", path)
		}
		members[path] = true
	}

	var input strings.Builder
	var names, expected []string
	var cases []struct {
		Name []byte
		Want bool
	}
	add := func(name string) {
		found := members[name]
		var output strings.Builder
		if found {
			output.WriteString("hit")
		} else {
			output.WriteString("miss")
		}
		input.WriteByte('0')
		for i := range len(name) {
			fmt.Fprintf(&input, " %d", name[i])
		}
		input.WriteByte('\n')
		names = append(names, name)
		cases = append(cases, struct {
			Name []byte
			Want bool
		}{[]byte(name), found})
		expected = append(expected, output.String())
	}

	for _, name := range []string{"", "/", "//", ".", "..", "net/http", "go/doc/comment", "hash/fnv", "vendor/net", "\x00", "\xff"} {
		add(name)
	}
	for _, path := range paths {
		for _, name := range []string{path, path[:len(path)-1], path + "\x00", path + "\xff", strings.ToUpper(path), " " + path, path + " ", "/" + path, path + "/", path + "/x"} {
			add(name)
		}
	}
	for i := range 256 {
		add(string([]byte{byte(i)}))
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			path := paths[random.IntN(len(paths))]
			raw := make([]byte, random.IntN(25))
			for i := range raw {
				raw[i] = byte(random.Uint32())
			}
			switch random.IntN(4) {
			case 0:
				add(path)
			case 1:
				add(path + "/" + string(raw))
			case 2:
				index := random.IntN(len(path))
				add(path[:index] + string([]byte{byte(random.Uint32())}) + path[index+1:])
			default:
				add(string(raw))
			}
		}
	}

	dir, err := os.MkdirTemp("", "golean-is-std-pkg-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "cases")
	data, err := json.Marshal(cases)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_DOC_IS_STD_PKG_CASES", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_DOC_IS_STD_PKG_CASES")
	const fixture = "difftest/go/doc/comment/is-std-pkg/testdata/is_std_pkg_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanIsStdPkg", fixture); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-comment-is-std-pkg", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			return fmt.Errorf("case %d, input %q: Lean = %q, want %q", i, names[i], got, expected[i])
		}
	}
	fmt.Printf("go/doc/comment.isStdPkg: %d raw-byte profiles agreed, including all %d pinned entries\n", len(expected), len(paths))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
