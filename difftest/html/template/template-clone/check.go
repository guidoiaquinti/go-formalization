package main

import (
	"bytes"
	"fmt"
	"html/template"
	"io"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func render(t *template.Template, name string) string {
	var output strings.Builder
	if err := t.ExecuteTemplate(&output, name, nil); err != nil {
		log.Fatal(err)
	}
	return output.String()
}

func main() {
	var input bytes.Buffer
	var want []string
	names := []string{"root", "child"}
	for receiver, name := range names {
		for executed := range 3 {
			fmt.Fprintln(&input, receiver, executed)
			root := template.Must(template.New("root").Parse(`R{{define "child"}}C{{end}}`))
			if executed != 0 {
				if err := root.Lookup(names[executed-1]).Execute(io.Discard, nil); err != nil {
					log.Fatal(err)
				}
			}
			got, err := root.Lookup(name).Clone()
			if executed != 0 {
				if got != nil || err == nil || err.Error() != fmt.Sprintf("html/template: cannot Clone %q after it has executed", name) {
					log.Fatalf("receiver %q, executed %d: got %v, err %v", name, executed, got, err)
				}
				want = append(want, "blocked "+name)
				continue
			}
			if err != nil || got == nil || got.Name() != name || got.Lookup(name) != got {
				log.Fatalf("receiver %q: got %v, err %v", name, got, err)
			}
			for _, key := range names {
				original, clone := root.Lookup(key), got.Lookup(key)
				if clone == nil || original == clone || original.Tree == clone.Tree ||
					original.Tree.Root == clone.Tree.Root || original.Tree.Root.String() != clone.Tree.Root.String() {
					log.Fatalf("receiver %q: wrong clone of %q", name, key)
				}
			}
			template.Must(got.Lookup("root").Parse(`N{{define "child"}}D{{end}}{{define "extra"}}E{{end}}`))
			if root.Lookup("extra") != nil || render(root, "root") != "R" || render(root, "child") != "C" ||
				render(got, "root") != "N" || render(got, "child") != "D" || render(got, "extra") != "E" {
				log.Fatalf("receiver %q: clone namespace was not independent", name)
			}
			want = append(want, name+" root=R' child=C'")
		}
	}
	for i, got := range check.LeanRows("godiff-html-template-template-clone", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("%d Template.Clone cases passed\n", len(want))
}
