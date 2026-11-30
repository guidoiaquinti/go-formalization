package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type row struct {
	Mode, Underlying                 int
	Offset, InnerOffset              int64
	HasName                          bool
	Outer, Inner, Name, Quoted, Want string
}

func position(offset int64, pointer string) string {
	words := make([]string, len(pointer))
	for i, b := range []byte(pointer) {
		words[i] = strconv.Itoa(int(b))
	}
	return fmt.Sprintf("%d:%s", offset, strings.Join(words, ","))
}

func receipt(first, second, unwrap, duplicate string) string {
	return strings.Join([]string{first, second, unwrap, duplicate}, "|")
}

func main() {
	rows := []struct {
		row
		reject string
	}{
		{row{Offset: 3, InnerOffset: 4, Outer: "/x", Inner: "/y", Underlying: 1,
			Want: receipt(position(7, "/x/y"), position(7, "/x/y"), "1", position(3, "/x"))},
			receipt(position(7, "/x/y"), position(4, "/y"), "1", position(3, "/x"))},
		{row{Offset: math.MaxInt64, InnerOffset: 1, Outer: "/x", Inner: "/y", Underlying: 2,
			Want: receipt(position(math.MinInt64, "/x/y"), position(math.MinInt64, "/x/y"), "2", position(math.MaxInt64, "/x"))},
			receipt(position(math.MaxInt64, "/x/y"), position(math.MaxInt64, "/x/y"), "2", position(math.MaxInt64, "/x"))},
		{row{Mode: 1, Offset: 3, InnerOffset: 4, Outer: "/x", Inner: "/y",
			Want: receipt(position(3, "/x"), position(4, "/y"), "0", position(3, "/x"))},
			receipt(position(7, "/x/y"), position(7, "/x/y"), "0", position(3, "/x"))},
		{row{Mode: 2, Offset: 5, InnerOffset: 2, Outer: "/p", Inner: "/q",
			Want: receipt(position(5, "/p"), position(2, "/q"), "0", position(5, "/p"))},
			receipt(position(7, "/p/q"), position(7, "/p/q"), "0", position(5, "/p"))},
		{row{Mode: 3, HasName: true, Outer: "/x",
			Want: receipt(position(0, "/x"), position(0, ""), "nil pointer", position(0, "/x/"))},
			receipt(position(0, "/x"), position(0, ""), "0", position(0, "/x"))},
		{row{Mode: 1, HasName: true, Outer: "/x", Name: "/~😀", Quoted: `"\u002f\u007e\ud83d\ude00"`,
			Want: receipt(position(0, "/x"), position(0, ""), "0", position(0, "/x/~1~0😀"))},
			receipt(position(0, "/x"), position(0, ""), "0", position(0, "/x//~😀"))},
		{row{Mode: 1, HasName: true, Offset: 11, Outer: "/x", Name: "\x00",
			Want: receipt(position(11, "/x"), position(0, ""), "0", position(11, "/x/\x00"))},
			receipt(position(11, "/x"), position(0, ""), "0", position(0, "/x/"))},
	}
	f, err := os.CreateTemp("", "golean-jsonv2-error-structures-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	var input bytes.Buffer
	enc := gob.NewEncoder(f)
	for _, r := range rows {
		must(enc.Encode(r.row))
		hasName := 0
		if r.HasName {
			hasName = 1
		}
		fmt.Fprint(&input, r.Mode, " ", r.Offset, " ", r.InnerOffset, " ", hasName, " ", r.Underlying)
		for _, s := range []string{r.Outer, r.Inner, r.Name} {
			fmt.Fprint(&input, " -2")
			for _, b := range []byte(s) {
				fmt.Fprint(&input, " ", b)
			}
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONV2_ERROR_STRUCTURES", f.Name()))
	must(os.Setenv("GOLEAN_JSONV2_ERROR_STRUCTURES_COUNT", strconv.Itoa(len(rows))))
	must(check.TestInPackage("encoding/json/v2", "TestGoLeanErrorStructures", "difftest/encoding/json/v2/error-structures/testdata/error_structures_test.go"))
	for i, got := range check.LeanRows("godiff-jsonv2-error-structures", len(rows), &input) {
		r := rows[i]
		if got != r.Want || got == r.reject {
			log.Fatalf("row %d: Lean %q, want %q, reject %q", i, got, r.Want, r.reject)
		}
	}
	fmt.Printf("%d literal error structure controls rejected %d altered outcomes\n", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
