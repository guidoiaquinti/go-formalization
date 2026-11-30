package main

import (
	"bytes"
	"encoding/json/jsontext"
	"fmt"
	"log"
	"math/rand"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type namedBytes []byte
type namedString string

func verify[Input ~[]byte | ~string](dst []byte, src Input, want string, fail bool, opts ...jsontext.Options) {
	got, err := jsontext.AppendFormat(dst, src, opts...)
	if string(got) != want || (err != nil) != fail {
		log.Fatalf("AppendFormat(%q, %q): got %q, %v, want %q, error=%t", dst, src, got, err, want, fail)
	}
}

func main() {
	var wire bytes.Buffer
	var expected []string
	for mode := range 2 {
		for failed := range 2 {
			for _, dst := range []string{"", "prefix", "\x00"} {
				for _, src := range []string{"", "1", " [2] ", "broken"} {
					fmt.Fprint(&wire, mode, " ", failed, " ", len(dst))
					for _, b := range []byte(dst + src) {
						fmt.Fprint(&wire, " ", b)
					}
					fmt.Fprintln(&wire)
					output, status := "1", "ok"
					if mode == 1 {
						output = "\n\t1"
					}
					if failed == 1 {
						output, status = src, "write error"
					}
					var octets []string
					for _, b := range []byte(dst + output) {
						octets = append(octets, strconv.Itoa(int(b)))
					}
					expected = append(expected, status+"|"+strings.Join(octets, ","))
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-append-format", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	verify(nil, "", "", true)
	verify([]byte("prefix"), jsontext.Value(" [ 1 ] "), "prefix[1]", false)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20_000 {
			number := strconv.FormatInt(int64(rng.Uint64()), 10)
			prefix := strconv.Itoa(rng.Intn(100)) + ":"
			src := " [ " + number + " ] "
			want := "[" + number + "]"
			multi, fail := rng.Intn(2) == 0, rng.Intn(4) == 0
			if multi {
				want = "[\n\t" + number + "\n]"
			}
			if fail {
				src, want = src+" false", src+" false"
			}
			opts := []jsontext.Options{jsontext.Multiline(multi)}
			switch rng.Intn(3) {
			case 0:
				verify([]byte(prefix), namedString(src), prefix+want, fail, opts...)
			case 1:
				verify([]byte(prefix), namedBytes(src), prefix+want, fail, opts...)
			case 2:
				// Destination appends two bytes before the source begins, so
				// output overlaps the source within the same backing array.
				start := len(prefix) + 2
				backing := make([]byte, start+len(src)+8)
				copy(backing, prefix)
				copy(backing[start:], src)
				verify(backing[:len(prefix)], backing[start:start+len(src)], prefix+want, fail, opts...)
			}
		}
	}
}
