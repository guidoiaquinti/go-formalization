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

type fixture struct {
	input, raw, status string
	offset             int
}

func main() {
	fixtures := []fixture{
		{"", "", "eof", 0},
		{" \t\n", "", "eof", 0},
		{" false \n null", "false", "ok", 6},
		{"\ttrue", "true", "ok", 5},
		{"null", "null", "ok", 4},
		{" \t[[false], []] true", "[[false], []]", "ok", 15},
		{"[false true]", "", "syntax", 0},
		{" [null,", "", "syntax", 0},
		{"[true,]", "", "syntax", 0},
		{" [", "", "syntax", 0},
		{" [ ] ", "[ ]", "ok", 4},
	}
	directed := len(fixtures)
	seeds := []int64{17, 29, 71, 103, 211}
	literals := []string{"true", "false", "null"}
	spaces := []string{"", " ", "\t", "\r\n"}
	for _, seed := range seeds {
		rng := rand.New(rand.NewSource(seed))
		for range 10000 {
			leading := spaces[rng.Intn(len(spaces))]
			inside := spaces[rng.Intn(len(spaces))]
			first := literals[rng.Intn(len(literals))]
			second := literals[rng.Intn(len(literals))]
			raw := "[" + first + "," + inside + second + "]"
			if rng.Intn(4) == 0 {
				fixtures = append(fixtures, fixture{leading + "[" + first + " " + second + "]", "", "syntax", 4})
			} else {
				fixtures = append(fixtures, fixture{leading + raw + " false", raw, "ok", 4 + len(leading) + len(raw)})
			}
		}
	}
	var wire bytes.Buffer
	want := make([]string, 0, len(fixtures))
	for i, f := range fixtures {
		start, input := 0, f.input
		if i >= directed {
			start, input = 4, "null"+f.input
		}
		dec := jsontext.NewDecoder(strings.NewReader(input))
		if start != 0 {
			if raw, err := dec.ReadValue(); err != nil || string(raw) != "null" {
				log.Fatalf("fixture %d: setup got %q, %v", i, raw, err)
			}
		}
		raw, err := dec.ReadValue()
		status := "ok"
		var syntax *jsontext.SyntacticError
		switch {
		case err == nil:
		case err == io.EOF:
			status = "eof"
		case errors.As(err, &syntax):
			status = "syntax"
		default:
			log.Fatalf("fixture %d: %v", i, err)
		}
		if string(raw) != f.raw || status != f.status || dec.InputOffset() != int64(f.offset) {
			log.Fatalf("fixture %d input %q: got %q %v at %d, want %q %s at %d",
				i, input, raw, err, dec.InputOffset(), f.raw, f.status, f.offset)
		}
		fmt.Fprint(&wire, start)
		for _, b := range []byte(input) {
			fmt.Fprintf(&wire, " %d", b)
		}
		fmt.Fprintln(&wire)
		var line strings.Builder
		fmt.Fprintf(&line, "%s %d", f.status, f.offset)
		for _, b := range []byte(f.raw) {
			fmt.Fprintf(&line, " %d", b)
		}
		want = append(want, line.String())
	}
	for i, got := range check.LeanRows("godiff-jsontext-decoder-read-value", len(fixtures), &wire) {
		if got != want[i] {
			log.Fatalf("fixture %d input %q: Lean %q, want %q", i, fixtures[i].input, got, want[i])
		}
	}
	fmt.Printf("%d Decoder.ReadValue cases passed\n", len(fixtures))
}
