package main

import (
	"fmt"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"log"
	"strings"
)

func main() {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "example.go", `package example
type T struct{}
func (T) Method() {}
`, 0)
	if err != nil {
		log.Fatal(err)
	}
	pkg, err := doc.NewFromFiles(fset, []*ast.File{file}, "example.org/doc")
	if err != nil {
		log.Fatal(err)
	}
	if got := string(pkg.HTML("Hello & goodbye.")); got != "<p>Hello &amp; goodbye.\n" {
		log.Fatalf("HTML ordinary paragraph = %q", got)
	}
	if got := string(pkg.Markdown("Hello & goodbye.")); got != "Hello & goodbye.\n" {
		log.Fatalf("Markdown ordinary paragraph = %q", got)
	}
	if got := string(pkg.Text("Hello & goodbye.")); got != "Hello & goodbye.\n" {
		log.Fatalf("Text ordinary paragraph = %q", got)
	}
	if got := string(pkg.HTML("Read [T.Method].")); !strings.Contains(got, `<a href="#T.Method">T.Method</a>`) {
		log.Fatalf("HTML did not resolve the package method: %q", got)
	}
	if got := string(pkg.Markdown("Read [T.Method].")); !strings.Contains(got, "[T.Method](#T.Method)") {
		log.Fatalf("Markdown did not resolve the package method: %q", got)
	}
	if got := string(pkg.Text("Read [T.Method].")); got != "Read T.Method.\n" {
		log.Fatalf("Text did not resolve the package method: %q", got)
	}
	var absent *doc.Package
	if got := string(absent.HTML("Plain text.")); got != "<p>Plain text.\n" {
		log.Fatalf("nil package without callback use = %q", got)
	}
	fmt.Println("Package rendering controls passed for all three formats and live receiver lookup")
}
