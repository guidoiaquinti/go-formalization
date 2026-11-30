package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Back                                []byte
	Length, Value, Width, Nanos, Format int
	Want                                string
}

func field(visible, backing string, reuse bool) string {
	return fmt.Sprintf("%s:%s:%t", wire(visible), wire(backing), reuse)
}

func main() {
	const trim = 35
	cases := []fixture{
		{[]byte("z?"), 1, 7, 2, 0, trim | 3<<16, field("z07", "z?", false) + "|" + field("z", "z?", true)},
		{[]byte("z??"), 1, -7, 2, 120300000, trim | 3<<16, field("z-07", "z-?", false) + "|" + field("z.12", "z.?", false)},
		{[]byte("p????????????"), 1, 7, 3, 1, trim | 1<<16, field("p007", "p007?????????", true) + "|" + field("p", "p.000000001??", true)},
		{[]byte("!"), 0, 7, 3, 0, 34, field("007", "0", false) + "|" + field(".", ".", false)},
		{nil, 0, math.MinInt, 0, 0, trim, field(strconv.Itoa(math.MinInt), "", false) + "|" + field("", "", true)},
	}
	f, err := os.CreateTemp("", "golean-time-format-append-review-")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, strconv.IntSize, " ", c.Length, " ", c.Value, " ", c.Width, " ", c.Nanos, " ", c.Format)
		for _, b := range c.Back {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(f.Close())
	var rejected [4]int
	for i, got := range check.LeanRows("godiff-time-format-append", len(cases), &input) {
		if want := cases[i].Want; got != want {
			log.Fatalf("row %d: Lean %q want %q", i, got, want)
		}
		parts := strings.Split(got, "|")
		wrong := [4]string{parts[0], parts[0], parts[1], parts[1]}
		if i == 0 {
			wrong[0] = field("z07", "z0", false)
		}
		if i == 1 {
			wrong[1] = field("z-07", "z??", false)
		}
		if i == 2 {
			wrong[2] = field("p", "p????????????", true)
		}
		if i == 3 {
			wrong[3] = field("", "!", true)
		}
		for j, w := range wrong {
			if w != parts[j/2] {
				rejected[j]++
			}
		}
	}
	if want := [4]int{1, 1, 1, 1}; rejected != want {
		log.Fatalf("mutation counts %v want %v", rejected, want)
	}
	must(os.Setenv("GOLEAN_TIME_FORMAT_APPEND", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanFormatAppend", "difftest/time/format-append/testdata/export_test.go",
		"difftest/time/format-append/testdata/format_test.go"))
	fmt.Printf("time append review: %d pinned Go and Lean fixtures, mutations %v\n", len(cases), rejected)
}

func wire(s string) string {
	parts := make([]string, len(s))
	for i, b := range []byte(s) {
		parts[i] = strconv.Itoa(int(b))
	}
	return strings.Join(parts, ",")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
