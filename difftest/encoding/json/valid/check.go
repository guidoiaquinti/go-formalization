package main

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	"fmt"
	"io"
	"log"
	"math/rand"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func classify(err error) int {
	switch err {
	case nil:
		return 0
	case io.EOF:
		return 1
	default:
		return 2
	}
}

func main() {
	var input bytes.Buffer
	var want []string
	add := func(source string, expected bool) {
		d := jsontext.NewDecoder(strings.NewReader(source),
			jsontext.AllowDuplicateNames(true), jsontext.AllowInvalidUTF8(true))
		_, err := d.ReadValue()
		first, trailing := classify(err), 2
		if err == nil {
			_, err = d.ReadToken()
			trailing = classify(err)
		}
		if got := json.Valid([]byte(source)); got != expected || (first == 0 && trailing == 1) != expected {
			log.Fatalf("source %q: Valid %t, read outcomes %d/%d, want %t", source, got, first, trailing, expected)
		}
		fmt.Fprintln(&input, first, trailing)
		want = append(want, strconv.FormatBool(expected))
	}
	for _, tc := range []struct {
		source string
		valid  bool
	}{
		{"", false}, {" \r\n\t", false}, {"null", true}, {"true false", false},
		{`{"a":1,"\u0061":2}`, true}, {"\"\xff\"", true},
		{`"\ud800"`, true}, {"00", false}, {"1e+", false}, {"-0.5E-02", true},
		{"[null,]", false}, {"null\v", false},
	} {
		add(tc.source, tc.valid)
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20_000 {
			a := strconv.FormatInt(int64(rng.Uint64()), 10)
			b := strconv.Quote("item " + strconv.Itoa(rng.Intn(1000)))
			pad := []string{"", " \n", "\t\r"}[rng.Intn(3)]
			var source string
			mode := rng.Intn(8)
			switch mode {
			case 0:
				source = a
			case 1:
				source = "[" + a + "," + b + "]"
			case 2:
				source = "{\"k\":" + a + ",\"\\u006b\":" + b + "}"
			case 3:
				source = "\"" + string([]byte{byte(128 + rng.Intn(64))}) + "\""
			case 4:
				source = a + " " + b
			case 5:
				source = "[" + a + ",]"
			case 6:
				source = "{\"k\":" + a
			case 7:
				source = b + "#"
			}
			add(pad+source+pad, mode < 4)
		}
	}
	for i, got := range check.LeanRows("godiff-json-valid", len(want), &input) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d encoding/json.Valid cases passed\n", len(want))
}
