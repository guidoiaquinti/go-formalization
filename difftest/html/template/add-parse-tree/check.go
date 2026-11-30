package main

import (
	"bytes"
	"fmt"
	"html/template"
	"io"
	"log"
	"strings"
	"text/template/parse"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var input bytes.Buffer
	var expected []string
	for executed := range 2 {
		for target, name := range []string{"root", "child", "new"} {
			for empty := range 2 {
				fmt.Fprintln(&input, executed, target, empty)
				root := template.Must(template.New("root").Parse(`existing{{define "child"}}child{{end}}`))
				if executed != 0 {
					if err := root.Execute(io.Discard, nil); err != nil {
						log.Fatal(err)
					}
				}
				source := "replacement"
				status := "new"
				if empty != 0 {
					source, status = "", "empty"
				}
				trees, err := parse.Parse("input", source, "{{", "}}")
				if err != nil {
					log.Fatal(err)
				}
				tree := trees["input"]
				old := root.Lookup(name)
				got, err := root.AddParseTree(name, tree)
				if executed != 0 {
					if got != nil || err == nil || err.Error() != "html/template: cannot Parse after Execute" ||
						root.Lookup(name) != old {
						log.Fatalf("executed %q: returned %v, error %v", name, got, err)
					}
					expected = append(expected, "executed -")
					continue
				}
				wantTree := tree
				if empty != 0 && name == "root" {
					wantTree, status = old.Tree, "old"
				}
				if err != nil || got == nil || got.Name() != name || root.Lookup(name) != got || got.Tree != wantTree {
					log.Fatalf("target %q empty %d: returned %v, error %v", name, empty, got, err)
				}
				if empty == 0 {
					var output strings.Builder
					if err := root.ExecuteTemplate(&output, name, nil); err != nil || output.String() != source {
						log.Fatalf("target %q: render %q, error %v", name, output.String(), err)
					}
				}
				expected = append(expected, fmt.Sprintf("%s %s %s %s", name, status, name, status))
			}
		}
	}
	for i, got := range check.LeanRows("godiff-html-template-add-parse-tree", len(expected), &input) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean %q, want %q", i+1, got, expected[i])
		}
	}
	fmt.Printf("%d AddParseTree cases passed\n", len(expected))
}
