package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"log"
	"math/rand/v2"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type traceRange struct {
	Name       string
	Start, End int
}

type view struct {
	Type   string
	Ranges []traceRange
}

type testCase struct {
	Views []view
	Want  string
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(views []view) {
		fmt.Fprint(&input, "0")
		marker := "whole"
		if len(views) > 0 && len(views[0].Ranges) > 0 {
			marker = "split"
		}
		expected := []string{marker}
		for _, v := range views {
			kind := 0
			if v.Type == "thread" {
				kind = 1
			}
			fmt.Fprintf(&input, " %d %d", kind, len(v.Ranges))
			url := "/trace?view=" + v.Type
			label := "View trace by " + v.Type
			if len(v.Ranges) == 0 {
				expected = append(expected, fmt.Sprintf("<li><a href=%q>%s</a></li>", url, label))
			}
			for _, r := range v.Ranges {
				name := 0
				if r.Name != "" {
					name = 1
				}
				fmt.Fprintf(&input, " %d %d %d", name, r.Start, r.End)
				target := fmt.Sprintf("%s&amp;start=%d&amp;end=%d", url, r.Start, r.End)
				expected = append(expected, fmt.Sprintf("<li><a href=%q>%s (%s)</a></li>", target, label, html.EscapeString(r.Name)))
			}
		}
		fmt.Fprintln(&input)
		cases = append(cases, testCase{views, strings.Join(expected, "|")})
	}
	add(nil)
	add([]view{{Type: "proc"}, {Type: "thread", Ranges: []traceRange{{Name: "<&\"' λ>", Start: -1, End: 0}}}})
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			views := make([]view, random.IntN(4))
			for i := range views {
				views[i].Type = []string{"proc", "thread"}[random.IntN(2)]
				views[i].Ranges = make([]traceRange, random.IntN(4))
				for j := range views[i].Ranges {
					name := []string{"", "<&\"' λ>"}[random.IntN(2)]
					views[i].Ranges[j] = traceRange{name, int(random.Uint64()), int(random.Uint64())}
				}
			}
			add(views)
		}
	}
	for i, got := range check.LeanRows("godiff-traceviewer-main-handler", len(cases), &input) {
		if got != cases[i].Want {
			return fmt.Errorf("case %d: got %q, want %q", i, got, cases[i].Want)
		}
	}
	file, err := os.CreateTemp("", "golean-traceviewer-main-handler-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	encodeErr := json.NewEncoder(file).Encode(cases)
	closeErr := file.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_MAIN_HANDLER_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/traceviewer/main-handler/testdata/main_handler_test.go"
	if err := check.TestInPackage("internal/trace/traceviewer", "TestGoLeanMainHandler", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched the dynamic timeline section on %d view lists\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
