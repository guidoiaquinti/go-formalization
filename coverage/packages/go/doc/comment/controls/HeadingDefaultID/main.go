package main

import (
	"fmt"
	"go/doc/comment"
	"log"
	"strings"
)

func main() {
	const spaced = " Go  Doc "
	for _, test := range []struct {
		name string
		text []comment.Text
		want string
	}{
		{"empty heading", nil, ""},
		{"whitespace heading", []comment.Text{comment.Plain("\t\u3000"), comment.Italic("\n")}, ""},
		{"interior spaces", []comment.Text{comment.Plain(spaced)}, "hdr-Go__Doc"},
		{"nested labels", []comment.Text{
			comment.Plain("Go "),
			&comment.Link{Text: []comment.Text{comment.Italic("Doc"), &comment.DocLink{Text: []comment.Text{comment.Plain(" v2")}}}},
		}, "hdr-Go_Doc_v2"},
		{"non-ASCII rune", []comment.Text{comment.Plain("Go 中")}, "hdr-Go__"},
	} {
		heading := comment.Heading{Text: test.text}
		if got := heading.DefaultID(); got != test.want {
			log.Fatalf("%s: got %q, want %q", test.name, got, test.want)
		}
	}
	// A slug formatter that collapses runs of whitespace emits one underscore.
	mutant := "hdr-" + strings.Join(strings.Fields(spaced), "_")
	const wantMutant = "hdr-Go_Doc"
	if mutant != wantMutant {
		log.Fatalf("whitespace-collapsing mutant: got %q, want %q", mutant, wantMutant)
	}
	heading := comment.Heading{Text: []comment.Text{comment.Plain(spaced)}}
	if got := heading.DefaultID(); got == mutant {
		log.Fatalf("whitespace-collapsing mutant matched Go: %q", got)
	}
	fmt.Printf("Go passed all five heading cases and rejected the whitespace-collapsing mutant: got %q, mutant %q\n", heading.DefaultID(), mutant)
}
