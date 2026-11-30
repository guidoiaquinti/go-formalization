package main

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func register(t *template.Template, funcs template.FuncMap) (same bool, panicText string) {
	defer func() {
		if p := recover(); p != nil {
			panicText = fmt.Sprint(p)
		}
	}()
	return t.Funcs(funcs) == t, ""
}

func observe(funcs template.FuncMap, wantPanic string) string {
	t := template.Must(template.New("root").Funcs(template.FuncMap{"f": func() int { return 1 }}).Parse("{{f}}"))
	same, got := register(t, funcs)
	if got != wantPanic || same != (wantPanic == "") {
		log.Fatalf("Funcs returned same=%v panic=%q, expected panic %q", same, got, wantPanic)
	}
	_, parseErr := t.New("probe").Parse("{{g}}")
	var out bytes.Buffer
	if err := t.Execute(&out, nil); err != nil {
		log.Fatal(err)
	}
	return out.String() + " " + fmt.Sprint(parseErr == nil)
}

func main() {
	values := []any{func() int { return 2 }, 1, 1, func() {}, func() (int, string) { return 2, "" }, func() (int, error) { return 2, nil }, func() (int, int, int) { return 2, 0, 0 }}
	messages := []string{"", `function name "1bad" is not a valid identifier`, "value for f not a function", "function f has 0 return values; should be 1 or 2", "invalid function signature for f: second return value should be error; is string", "", "function f has 3 return values; should be 1 or 2"}
	codes := []int{0, 1, 2, 3, 4, 0, 3}
	var input, expected bytes.Buffer
	replacement := func() int { return 2 }
	for profile, value := range values {
		name := "f"
		if profile == 1 {
			name = "1bad"
		}
		wantExec := 1
		if codes[profile] == 0 {
			wantExec = 2
		}
		if got := observe(template.FuncMap{name: value}, messages[profile]); got != fmt.Sprintf("%d false", wantExec) {
			log.Fatalf("profile %d: %s", profile, got)
		}
		fmt.Fprintln(&input, profile, 0)
		fmt.Fprintln(&expected, codes[profile], wantExec, 0)
	}
	if got := observe(template.FuncMap{"f": replacement, "g": replacement}, ""); got != "2 true" {
		log.Fatal(got)
	}
	fmt.Fprintln(&input, "0 1")
	fmt.Fprintln(&expected, "0 2 2")
	if got := observe(template.FuncMap{"f": replacement, "g": 1}, "value for g not a function"); got != "1 false" && got != "2 false" {
		log.Fatal(got)
	}
	fmt.Fprintln(&input, "2 1\n2 2")
	fmt.Fprintln(&expected, "2 2 0\n2 1 0")
	rows := strings.Split(strings.TrimSuffix(expected.String(), "\n"), "\n")
	for i, got := range check.LeanRows("godiff-html-template-funcs", len(rows), &input) {
		if got != rows[i] {
			log.Fatalf("row %d: Lean %q, expected %q", i, got, rows[i])
		}
	}
	fmt.Printf("Checked %d Lean rows and nine Go registration cases\n", len(rows))
}
