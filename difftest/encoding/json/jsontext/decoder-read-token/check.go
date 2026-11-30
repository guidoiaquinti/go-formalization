package main

import (
	"bytes"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	fixtures := []struct{ source, trace string }{
		{"", "eof@0"},
		{" \t\n\r", "eof@0"},
		{"true false null", "116@4 102@10 110@15 eof@15"},
		{"[]", "91@1 93@2 eof@2"},
		{"[true, false, null]", "91@1 116@5 102@12 110@18 93@19 eof@19"},
		{"[[false],[]] true", "91@1 91@2 102@7 93@8 91@10 93@11 93@12 116@17 eof@17"},
		{"[true false]", "91@1 116@5 syntax@5"},
		{"[,true]", "91@1 syntax@1"},
		{"[true,]", "91@1 116@5 syntax@5"},
		{"[true: false]", "91@1 116@5 syntax@5"},
		{"[true   ", "91@1 116@5 syntax@5"},
		{"[true,", "91@1 116@5 syntax@5"},
		{"]", "syntax@0"},
	}
	// Generate triples with varied whitespace and either a valid or missing separator.
	tokens := []string{"null", "false", "true"}
	spaces := []string{"", " ", "\t", "\r\n"}
	seeds := []int64{17, 29, 71, 103, 211}
	for _, seed := range seeds {
		rng := rand.New(rand.NewSource(seed))
		for range 10000 {
			source, trace := "[", "91@1"
			valid := true
			for i := range 3 {
				if i > 0 {
					if rng.Intn(8) == 0 {
						trace += fmt.Sprintf(" syntax@%d", len(source))
						source += " " + tokens[rng.Intn(len(tokens))]
						valid = false
						break
					}
					source += ","
				}
				token := tokens[rng.Intn(len(tokens))]
				source += spaces[rng.Intn(len(spaces))] + token
				trace += fmt.Sprintf(" %d@%d", token[0], len(source))
			}
			if valid {
				source += spaces[rng.Intn(len(spaces))] + "]"
				trace += fmt.Sprintf(" 93@%d eof@%d", len(source), len(source))
			}
			fixtures = append(fixtures, struct{ source, trace string }{source, trace})
		}
	}
	var wire bytes.Buffer
	for i, fixture := range fixtures {
		dec := jsontext.NewDecoder(strings.NewReader(fixture.source))
		var trace []string
		for {
			token, err := dec.ReadToken()
			offset := dec.InputOffset()
			if err == nil {
				trace = append(trace, fmt.Sprintf("%d@%d", byte(token.Kind()), offset))
				continue
			}
			status := "syntax"
			var syntax *jsontext.SyntacticError
			if err == io.EOF {
				status = "eof"
			} else if !errors.As(err, &syntax) {
				log.Fatalf("%q: unexpected error %v", fixture.source, err)
			}
			trace = append(trace, fmt.Sprintf("%s@%d", status, offset))
			break
		}
		if got := strings.Join(trace, " "); got != fixture.trace {
			log.Fatalf("%q: Go %q, want %q", fixture.source, got, fixture.trace)
		}
		fmt.Fprint(&wire, i)
		for _, b := range []byte(fixture.source) {
			fmt.Fprintf(&wire, " %d", b)
		}
		fmt.Fprintln(&wire)
	}
	for i, got := range check.LeanRows("godiff-jsontext-decoder-read-token", len(fixtures), &wire) {
		if got != fixtures[i].trace {
			log.Fatalf("%q: Lean %q, want %q", fixtures[i].source, got, fixtures[i].trace)
		}
	}
	fmt.Printf("%d Decoder.ReadToken traces passed\n", len(fixtures))
}
