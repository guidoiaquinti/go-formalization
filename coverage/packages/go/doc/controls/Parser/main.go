package main

import (
	"fmt"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"log"
)

func panics(f func()) (got bool) {
	defer func() { got = recover() != nil }()
	f()
	return
}

func main() {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "sample.go", `package sample
import alias "example.org/imported"
type T struct{}
func (T) Method() {}
`, 0)
	if err != nil {
		log.Fatal(err)
	}
	pkg, err := doc.NewFromFiles(fset, []*ast.File{file}, "example.org/sample")
	if err != nil {
		log.Fatal(err)
	}
	first, second := pkg.Parser(), pkg.Parser()
	if first == nil || second == nil || first == second || first.Words != nil || second.Words != nil ||
		first.LookupPackage == nil || first.LookupSym == nil || second.LookupPackage == nil || second.LookupSym == nil {
		log.Fatal("Parser did not allocate fresh default configuration with both lookup callbacks")
	}
	if path, ok := first.LookupPackage("alias"); !ok || path != "example.org/imported" {
		log.Fatalf("bound import lookup returned (%q,%t)", path, ok)
	}
	if !first.LookupSym("T", "Method") || first.LookupSym("T", "Missing") {
		log.Fatal("bound symbol lookup did not use the package's symbols")
	}
	pkg.Name = "renamed"
	if path, ok := first.LookupPackage("renamed"); !ok || path != "" {
		log.Fatalf("callback did not follow its live package: (%q,%t)", path, ok)
	}
	first.LookupPackage = nil
	first.Words = map[string]string{"custom": ""}
	if second.LookupPackage == nil || second.Words != nil || pkg.Parser().Words != nil {
		log.Fatal("customizing a parser affected another parser")
	}

	var absent *doc.Package
	deferred := absent.Parser()
	if deferred.LookupPackage == nil || deferred.LookupSym == nil ||
		!panics(func() { deferred.LookupPackage("sample") }) ||
		!panics(func() { deferred.LookupSym("", "T") }) {
		log.Fatal("nil receiver was not captured lazily by both lookup callbacks")
	}
	fmt.Println("Parser controls passed for live binding, fresh configuration and deferred nil panic")
}
