package main

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"math/rand"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const header = "; defined templates are: "

type entry struct {
	name    string
	defined bool
}

func parseNames(text string) ([]string, error) {
	if text == "" {
		return nil, nil
	}
	rest, ok := strings.CutPrefix(text, header)
	if !ok || rest == "" {
		return nil, fmt.Errorf("invalid template list %q", text)
	}
	var names []string
	for {
		quoted, err := strconv.QuotedPrefix(rest)
		if err != nil {
			return nil, err
		}
		name, err := strconv.Unquote(quoted)
		if err != nil {
			return nil, err
		}
		if quoted != strconv.Quote(name) {
			return nil, fmt.Errorf("noncanonical quoted name %q", quoted)
		}
		names = append(names, name)
		rest = strings.TrimPrefix(rest, quoted)
		if rest == "" {
			return names, nil
		}
		rest, ok = strings.CutPrefix(rest, ", ")
		if !ok {
			return nil, fmt.Errorf("invalid separator in %q", text)
		}
	}
}

func main() {
	cases := [][]entry{nil, {{"missing", false}}, {{"only", true}}, {{"a, b", true}, {"q\"\\\n", true}, {"\xff", true}, {"", true}}}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20_000 {
			var entries []entry
			for i := range rng.Intn(6) {
				data := make([]byte, rng.Intn(14))
				rng.Read(data)
				entries = append(entries, entry{strconv.Itoa(i) + ":" + string(data), rng.Intn(2) == 0})
			}
			cases = append(cases, entries)
		}
	}
	var wire bytes.Buffer
	want := make([]string, len(cases))
	for i, entries := range cases {
		root := template.New("root")
		var expectedNames, quoted []string
		wire.WriteByte('0')
		for j, e := range entries {
			if j != 0 {
				wire.WriteString(" -1")
			}
			if !e.defined {
				wire.WriteString(" 0")
				root.New(e.name)
				continue
			}
			wire.WriteString(" 1")
			for _, b := range []byte(e.name) {
				fmt.Fprint(&wire, " ", b)
			}
			if _, err := root.New(e.name).Parse("body"); err != nil {
				log.Fatalf("row %d name %q: %v", i, e.name, err)
			}
			expectedNames = append(expectedNames, e.name)
			quoted = append(quoted, strconv.Quote(e.name))
		}
		wire.WriteByte('\n')
		listing := root.DefinedTemplates()
		got, err := parseNames(listing)
		slices.Sort(got)
		slices.Sort(expectedNames)
		if err != nil || !slices.Equal(got, expectedNames) {
			log.Fatalf("row %d: Go %q, expected names %q, error %v", i, listing, expectedNames, err)
		}
		if len(quoted) > 0 {
			rendered := []byte(header + strings.Join(quoted, ", "))
			fields := make([]string, len(rendered))
			for j, b := range rendered {
				fields[j] = strconv.Itoa(int(b))
			}
			want[i] = strings.Join(fields, ",")
		}
	}
	for i, got := range check.LeanRows("godiff-html-template-defined-templates", len(cases), &wire) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, expected %q", i, got, want[i])
		}
	}
	fmt.Printf("Go and Lean matched the defined-template specification on %d cases\n", len(cases))
}
