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

func main() {
	fixtures := []struct{ source, want string }{
		{"", "ok R C -"},
		{"B", "ok B C -"},
		{`{{define "child"}}D{{end}}`, "ok R D -"},
		{`{{define "extra"}}E{{end}}`, "ok R C E"},
		{`B{{define "child"}}D{{end}}{{define "extra"}}E{{end}}`, "ok B D E"},
		{`{{define "extra"}}E{{end}}{{`, "syntax R C -"},
	}
	var input bytes.Buffer
	var want []string
	for executed := range 2 {
		for fixture, tc := range fixtures {
			fmt.Fprintln(&input, executed, fixture)
			root := template.Must(template.New("root").Parse(`R{{define "child"}}C{{end}}`))
			child := root.Lookup("child")
			if executed != 0 {
				if err := root.Execute(io.Discard, nil); err != nil {
					log.Fatal(err)
				}
			}
			expected := tc.want
			if executed != 0 {
				expected = "executed R C -"
			}
			got, err := root.Parse(tc.source)
			status := "ok"
			if err != nil {
				status = "syntax"
				if err.Error() == "html/template: cannot Parse after Execute" {
					status = "executed"
				} else if !strings.HasPrefix(err.Error(), "template: root:") {
					log.Fatalf("fixture %d: unexpected parse error %v", fixture, err)
				}
			}
			if (err == nil && got != root) || (err != nil && got != nil) ||
				root.Lookup("root") != root || root.Lookup("child") != child {
				log.Fatalf("fixture %d: wrong association identity, result %v, error %v", fixture, got, err)
			}
			var output []string
			for _, name := range []string{"root", "child", "extra"} {
				if tmpl := root.Lookup(name); tmpl != nil {
					var rendered strings.Builder
					if err := root.ExecuteTemplate(&rendered, name, nil); err != nil || rendered.String() != tmpl.Tree.Root.String() {
						log.Fatalf("fixture %d template %s: render %q, error %v", fixture, name, rendered.String(), err)
					}
					output = append(output, rendered.String())
				} else {
					output = append(output, "-")
				}
			}
			if actual := status + " " + strings.Join(output, " "); actual != expected {
				log.Fatalf("fixture %d: Go %q, want %q", fixture, actual, expected)
			}
			want = append(want, expected)
		}
	}
	for i, got := range check.LeanRows("godiff-html-template-template-parse", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("%d Template.Parse cases passed\n", len(want))
}
