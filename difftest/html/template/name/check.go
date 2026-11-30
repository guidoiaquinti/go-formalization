package main

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"math/rand"
	"runtime"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func nameResult(t *template.Template) (result string) {
	defer func() {
		if problem := recover(); problem != nil {
			if _, ok := problem.(runtime.Error); !ok {
				panic(problem)
			}
			result = "panic"
		}
	}()
	return render("name", t.Name())
}

func render(prefix, name string) string {
	var row bytes.Buffer
	row.WriteString(prefix)
	for i := range len(name) {
		fmt.Fprintf(&row, " %d", name[i])
	}
	return row.String()
}

func main() {
	names := []string{"", "main", "é", "x y", "line\nbreak", "x\x00y", "\xff\xfe"}
	for value := range 256 {
		names = append(names, string([]byte{byte(value)}))
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 20_000 {
			data := make([]byte, random.Intn(65))
			random.Read(data)
			names = append(names, string(data))
		}
	}
	var input bytes.Buffer
	input.WriteString("0\n1\n")
	for _, name := range names {
		fmt.Fprintln(&input, render("2", name))
	}
	rows := check.LeanRows("godiff-html-template-name", len(names)+2, &input)
	for i, receiver := range []*template.Template{nil, {}} {
		if actual := nameResult(receiver); actual != "panic" || rows[i] != "panic" {
			log.Fatalf("receiver state %d: Go %q, Lean %q, want panic", i, actual, rows[i])
		}
	}
	for i, name := range names {
		want := render("name", name)
		if actual := nameResult(template.New(name)); actual != want || rows[i+2] != want {
			log.Fatalf("row %d: Go %q, Lean %q, want %q", i+2, actual, rows[i+2], want)
		}
	}
	fmt.Printf("%d rows agree: nil and zero values, byte boundaries, and seeds 17, 2718, 65537\n", len(rows))
}
