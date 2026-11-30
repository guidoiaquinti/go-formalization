package main

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var options = []string{"missingkey=default", "missingkey=invalid", "missingkey=zero", "missingkey=error", "", "missingkey=unknown", "missingkey=zero=extra"}

func apply(t *template.Template, opts []string) (same bool, panicText string) {
	defer func() {
		if p := recover(); p != nil {
			panicText = fmt.Sprint(p)
		}
	}()
	return t.Option(opts...) == t, ""
}

func main() {
	var wire bytes.Buffer
	var results []string
	modes := map[string]int{"missingkey=default": 0, "missingkey=invalid": 0, "missingkey=zero": 1, "missingkey=error": 2}
	initial := []string{"missingkey=default", "missingkey=zero", "missingkey=error"}
	var visit func(int, []int)
	visit = func(start int, seq []int) {
		mode, panicText := start, ""
		opts := make([]string, len(seq))
		for i, k := range seq {
			opts[i] = options[k]
		}
		for _, opt := range opts {
			if next, ok := modes[opt]; ok {
				mode = next
				continue
			}
			if opt == "" {
				panicText = "empty option string"
			} else {
				panicText = "unrecognized option: " + opt
			}
			break
		}
		t := template.Must(template.New("root").Parse(`{{define "child"}}start{{.missing}}{{end}}`)).Option(initial[start])
		same, gotPanic := apply(t, opts)
		var out bytes.Buffer
		err := t.ExecuteTemplate(&out, "child", map[string]int{})
		wantOut := []string{"start", "start0", "start"}[mode]
		if gotPanic != panicText || same != (panicText == "") || out.String() != wantOut || (err != nil) != (mode == 2) ||
			mode == 2 && !strings.Contains(err.Error(), `map has no entry for key "missing"`) {
			log.Fatalf("initial %d options %q: got same=%v panic=%q output=%q error=%v, expected mode %d panic %q", start, opts, same, gotPanic, out.String(), err, mode, panicText)
		}
		fmt.Fprint(&wire, start)
		for _, k := range seq {
			fmt.Fprint(&wire, " ", k)
		}
		wire.WriteByte('\n')
		results = append(results, fmt.Sprintf("%d|%s", mode, panicText))
		if len(seq) < 3 {
			for k := range options {
				visit(start, append(seq, k))
			}
		}
	}
	for start := range initial {
		visit(start, nil)
	}
	for i, got := range check.LeanRows("godiff-html-template-option", len(results), &wire) {
		if got != results[i] {
			log.Fatalf("row %d: Lean %q, expected %q", i, got, results[i])
		}
	}
	fmt.Printf("Go and Lean agreed on all %d option sequences\n", len(results))
}
