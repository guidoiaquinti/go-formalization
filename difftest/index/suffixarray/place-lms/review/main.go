package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Text       []byte
	Mode, Size int
	Want       string
}

func main() {
	const multi = "2/0:0,1:3,2:0,5:95,6:96/0:0,2:5,"
	const single = "1/0:0,1:1,2:0,4:95,5:96/0:0,1:1,2:4,"
	var cases []fixture
	for _, mode := range []int{0, 1, 2} {
		for _, tc := range []struct {
			text       []byte
			stem, freq string
		}{
			{[]byte{2, 1, 2, 1, 2}, multi, "0:0,1:2,2:3"},
			{[]byte{2, 1, 1, 2}, single, "0:0,1:2"},
		} {
			profile := func(size int) string {
				freq := ""
				if mode != 0 {
					freq = tc.freq
					if size > 3 {
						freq += ",3:0"
					}
					freq += fmt.Sprintf(",%d:91,%d:92", size, size+1)
				}
				return tc.stem + fmt.Sprintf("%d:93,%d:94/", size, size+1) + freq
			}
			a, b := profile(256), profile(3)
			cases = append(cases, fixture{tc.text, mode, 3, strings.Join([]string{a, a, b, b}, "|")})
		}
	}
	file, err := os.CreateTemp("", "review-suffix-place-")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		must(enc.Encode(c))
		fmt.Fprintf(&input, "%d %d", c.Mode, c.Size)
		for _, b := range c.Text {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_SUFFIX_LMS_PLACEMENT", file.Name()))
	must(check.TestInPackage("index/suffixarray", "TestGoLeanLmsPlacement", "difftest/index/suffixarray/place-lms/testdata/place_test.go"))
	rows := check.LeanRows("godiff-suffixarray-place-lms", len(cases), &input)
	for i, row := range rows {
		if row != cases[i].Want {
			log.Fatalf("row %d yielded %q; want %q", i, row, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, field int
		mutated    string
	}{
		{0, 1, "0:1,1:3,2:0,5:95,6:96"}, // Leave the leftmost marker.
		{1, 1, "0:0,4:95,5:96"},         // Clear the lone marker.
		{0, 2, "0:0,1:1,2:5,"},          // Skip the decrement for the clear.
		{3, 0, "0"},                     // Lose S type across equal symbols.
	} {
		for _, variant := range strings.Split(rows[m.row], "|") {
			if strings.HasPrefix(strings.Split(variant, "/")[m.field], m.mutated) {
				log.Fatalf("row %d accepted mutated expectation %q", m.row, m.mutated)
			}
		}
	}
	log.Print("6 fixed cases passed on 4 pinned Go and Lean variants, rejecting 16 mutated field expectations")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
