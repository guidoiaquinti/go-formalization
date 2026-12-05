package main

import (
	"fmt"
	"go/ast"
	"go/doc"
	"go/doc/comment"
	"go/parser"
	"go/token"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	pkg                      *doc.Package
	alias, path, sym, method string
}

func parsed(name, alias, path, sym, method string) fixture {
	fset := token.NewFileSet()
	source := fmt.Sprintf("package %s\nimport %s %q\ntype T struct{}\nfunc (T) %s() {}\nvar %s = %s.New\n",
		name, alias, path, method, sym, alias)
	file, err := parser.ParseFile(fset, "example.go", source, 0)
	if err != nil {
		log.Fatal(err)
	}
	pkg, err := doc.NewFromFiles(fset, []*ast.File{file}, "example.test/"+name)
	if err != nil {
		log.Fatal(err)
	}
	return fixture{pkg, alias, path, sym, method}
}

func panics(f func()) (yes bool) {
	defer func() { yes = recover() != nil }()
	f()
	return
}

// Probe the receiver after method binding. Name changes distinguish reading
// the original package from retaining a copy of its state.
func snapshot(parser *comment.Parser, fixtures []fixture, category int) string {
	if parser == nil || parser.Words != nil || parser.LookupPackage == nil || parser.LookupSym == nil {
		log.Fatalf("receiver %d: missing parser, initial config or method value", category)
	}
	if category == 0 {
		if !panics(func() { parser.LookupPackage("any") }) || !panics(func() { parser.LookupSym("", "Any") }) {
			log.Fatal("nil binding must defer both panics until invocation")
		}
		return "true panic panic"
	}
	f := fixtures[category]
	original := f.pkg.Name
	currentName := fmt.Sprintf("changed%d", category)
	f.pkg.Name = currentName
	defer func() { f.pkg.Name = original }()
	if path, ok := parser.LookupPackage(currentName); !ok || path != "" {
		log.Fatalf("receiver %d: present name yielded (%q,%t)", category, path, ok)
	}
	if path, ok := parser.LookupPackage(original); ok || path != "" {
		log.Fatalf("receiver %d: old name yielded (%q,%t)", category, path, ok)
	}
	symCategory := 0
	for i, entry := range fixtures {
		if entry.alias == "" {
			continue
		}
		path, ok := parser.LookupPackage(entry.alias)
		present := i == category
		if ok != present || (present && path != entry.path) || (!present && path != "") {
			log.Fatalf("receiver %d: import alias %q yielded (%q,%t)", category, entry.alias, path, ok)
		}
		if symbol, method := parser.LookupSym("", entry.sym), parser.LookupSym("T", entry.method); symbol != present || method != present {
			log.Fatalf("receiver %d: symbol %q, method %q yielded (%t,%t)", category, entry.sym, entry.method, symbol, method)
		}
		if present {
			symCategory = i
		}
	}
	return fmt.Sprintf("true %d %d", category, symCategory)
}

func main() {
	fixtures := []fixture{
		{},
		{pkg: &doc.Package{}},
		parsed("one", "aliasone", "example.test/import-one", "One", "MethodOne"),
		parsed("two", "aliastwo", "example.test/import-two", "Two", "MethodTwo"),
	}
	var input strings.Builder
	var expected []string
	for i, first := range fixtures {
		for j, second := range fixtures {
			a, b := first.pkg.Parser(), second.pkg.Parser()
			aView := snapshot(a, fixtures, i)
			if a == b {
				log.Fatalf("receivers %d,%d shared their parser allocation", i, j)
			}
			*a = comment.Parser{
				Words:         map[string]string{"custom": "/link"},
				LookupPackage: func(string) (string, bool) { panic("modified package lookup") },
				LookupSym:     func(string, string) bool { panic("modified symbol lookup") },
			}
			c := first.pkg.Parser()
			if c == a || c == b {
				log.Fatalf("receivers %d,%d returned a previously allocated parser", i, j)
			}
			fmt.Fprintf(&input, "%d %d\n", i, j)
			expected = append(expected, fmt.Sprintf("true | %s | %s | %s",
				aView, snapshot(b, fixtures, j), snapshot(c, fixtures, i)))
		}
	}
	for i, got := range check.LeanRows("godiff-doc-package-parser", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("receiver profile %d: Lean %q, Go %q", i, got, expected[i])
		}
	}
	fmt.Printf("Package.Parser agreed on %d receiver pairs and 48 allocations\n", len(expected))
}
