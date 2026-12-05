package main

import (
	"fmt"
	"go/ast"
	"go/doc"
	"go/doc/comment"
	"go/parser"
	"go/token"
	"log"
	"reflect"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func parsedPackage() *doc.Package {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "example.go", "// Package sample is an example.\npackage sample\nimport \"fmt\"\nvar V = fmt.Sprint(1)\n", parser.ParseComments)
	if err != nil {
		log.Fatal(err)
	}
	pkg, err := doc.NewFromFiles(fset, []*ast.File{file}, "example.test/sample")
	if err != nil {
		log.Fatal(err)
	}
	return pkg
}

func main() {
	receivers := []*doc.Package{
		nil,
		{},
		{Doc: "custom docs", Name: "named", ImportPath: "example.test/named", Imports: []string{"fmt"}},
		parsedPackage(),
	}
	var input strings.Builder
	const zero = "0 false false 0 0 0 0"
	want := fmt.Sprintf("true | %s | %s | %s", zero, zero, zero)
	for i, first := range receivers {
		for j, second := range receivers {
			a, b := first.Printer(), second.Printer()
			if a == nil || b == nil || a == b || !reflect.ValueOf(*a).IsZero() || !reflect.ValueOf(*b).IsZero() {
				log.Fatalf("receivers %d,%d did not yield two distinct zero-configured printers", i, j)
			}
			*a = comment.Printer{
				HeadingLevel: 4, HeadingID: func(*comment.Heading) string { return "heading" },
				DocLinkURL: func(*comment.DocLink) string { return "link" }, DocLinkBaseURL: "/base",
				TextPrefix: "prefix", TextCodePrefix: "code", TextWidth: 27,
			}
			c := first.Printer()
			if c == nil || c == a || c == b || !reflect.ValueOf(*c).IsZero() || !reflect.ValueOf(*b).IsZero() {
				log.Fatalf("receivers %d,%d shared printer configuration or identity", i, j)
			}
			fmt.Fprintf(&input, "%d %d\n", i, j)
		}
	}
	count := len(receivers) * len(receivers)
	for i, got := range check.LeanRows("godiff-doc-package-printer", count, strings.NewReader(input.String())) {
		if got != want {
			log.Fatalf("receiver profile %d: Lean %q, want %q", i, got, want)
		}
	}
	fmt.Printf("Package.Printer zero configuration and fresh identity agreed on %d receiver pairs\n", count)
}
