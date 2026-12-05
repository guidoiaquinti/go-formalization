package main

import (
	"fmt"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"log"
)

func main() {
	for _, test := range []struct{ input, want string }{
		{"A. Example. Next.", "A. Example."},
		{"First。Second.", "First。"},
		{"One\ntwo. Next.", "One two."},
		{"One\n two. Next.", "One"},
		{"First paragraph\n\nSecond paragraph", "First paragraph"},
		{"COPYRIGHT Example", ""},
		{"\tcode only\n\tmore code", "code only more code"},
		{"\tcode block\n\nParagraph.", ""},
	} {
		if got := doc.Synopsis(test.input); got != test.want {
			log.Fatalf("Synopsis(%q) = %q, want %q", test.input, got, test.want)
		}
	}

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "example.go", "package example\nvar Target int", 0)
	if err != nil {
		log.Fatal(err)
	}
	pkg, err := doc.NewFromFiles(fset, []*ast.File{file}, "example.org/doc")
	if err != nil {
		log.Fatal(err)
	}
	if bound, empty := pkg.Synopsis("Read [Target] now."), doc.Synopsis("Read [Target] now."); bound != "Read Target now." || empty != "Read [Target] now." {
		log.Fatalf("package and default Synopsis = (%q, %q)", bound, empty)
	}
	savedPrefixes := doc.IllegalPrefixes
	defer func() { doc.IllegalPrefixes = savedPrefixes }()
	doc.IllegalPrefixes = []string{"custom"}
	if got := doc.Synopsis("CUSTOM note. Second."); got != "" {
		log.Fatalf("Synopsis ignored the live prefix list: %q", got)
	}
	if got := pkg.Synopsis("Copyright example."); got != "Copyright example." {
		log.Fatalf("Package.Synopsis retained a removed prefix: %q", got)
	}
	fmt.Println("Synopsis controls passed for sentence, whitespace, prefix, paragraph and receiver binding")
}
