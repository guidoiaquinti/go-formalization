package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Text                  []byte
	Offset, Head, Scratch int
	Want                  string
}

func main() {
	cases := []struct {
		text         string
		offset, head int
		literal      string
	}{
		{"", 12, 41, "41:"},
		{"\xff", 270, -19, "-19:0"},
		{"banana", 0, 99, "-1:5,3,1,0,4,2"},
		{"mississippi", 256, 0, "-1:10,7,4,1,0,9,8,6,3,5,2"},
		{"abaabaaba", 271, -1, "-1:8,5,2,6,3,0,7,4,1"},
		{"\xff\x00\xf0\xf1\x00", 271, 2, "-1:4,1,2,3,0"},
		{"\x00\xff\x00\xff\x00", 50000, -5, "-1:4,2,0,3,1"},
		{"yyyyy", 23, 11, "-1:4,3,2,1,0"},
	}
	f, err := os.CreateTemp("", "sais-review-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	wants := make([]string, 0, len(cases)*3)
	for _, c := range cases {
		for scratch := range 3 {
			want := strings.Repeat(c.literal+"|", 3) + c.literal
			wants = append(wants, want)
			must(enc.Encode(fixture{[]byte(c.text), c.offset, c.head, scratch, want}))
			fmt.Fprint(&input, c.offset, " ", c.head)
			for _, b := range []byte(c.text) {
				fmt.Fprint(&input, " ", b)
			}
			input.WriteByte('\n')
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_SUFFIX_SAIS", f.Name()))
	must(check.TestInPackage("index/suffixarray", "TestGoLeanSais", "difftest/index/suffixarray/sais/testdata/sais_test.go"))
	rows := check.LeanRows("godiff-suffixarray-sais", len(wants), strings.NewReader(input.String()))
	for i, got := range rows {
		if got != wants[i] {
			log.Fatalf("row %d: got %q want %q", i, got, wants[i])
		}
	}
	for _, m := range []struct {
		row, variant int
		wrong        string
	}{
		{0, 0, "-1:"},
		{1, 1, "-1:0"},
		{2, 0, "99:5,3,1,0,4,2"},
		{2, 1, "-1:1,3,5,0,2,4"},
		{3, 1, "-1:10,1,4,7,0,8,9,2,3,5,6"},
		{4, 2, "-1:2,5,8,0,3,6,1,4,7"},
		{5, 2, "-1:2,3,0,4,1"},
		{5, 3, "2:4,1,2,3,0"},
		{6, 3, "-1:0,2,4,1,3"},
		{7, 0, "-1:0,1,2,3,4"},
	} {
		for scratch := range 3 {
			if strings.Split(rows[m.row*3+scratch], "|")[m.variant] == m.wrong {
				log.Fatalf("case %d variant %d scratch %d accepted mutant", m.row, m.variant, scratch)
			}
		}
	}
	fmt.Println("Twenty-four pinned Go and Lean suffix-order fixtures reject thirty incorrect observations")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
