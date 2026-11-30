package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var sentinel = errors.New("fixture marshaler error")

type broken struct{}

func (broken) MarshalJSON() ([]byte, error) { return []byte("null"), sentinel }

func main() {
	var wire bytes.Buffer
	var want []string
	add := func(v any, prefix, indent, expected string) {
		got, err := json.MarshalIndent(v, prefix, indent)
		raw, encodeErr := json.Marshal(v)
		if expected == "encode" {
			if got != nil || err == nil || encodeErr == nil || err.Error() != encodeErr.Error() ||
				(errors.Is(encodeErr, sentinel) && !errors.Is(err, sentinel)) {
				log.Fatalf("value %T: bytes %q, error %v, direct Marshal error %v", v, got, err, encodeErr)
			}
			fmt.Fprintln(&wire, "0 0 0 0")
			want = append(want, expected)
			return
		}
		var formatted bytes.Buffer
		if encodeErr != nil {
			log.Fatal(encodeErr)
		}
		if formatErr := json.Indent(&formatted, raw, prefix, indent); formatErr != nil || err != nil ||
			string(got) != expected || formatted.String() != expected {
			log.Fatalf("value %T: bytes %q, error %v, Indent %q %v, want %q",
				v, got, err, formatted.String(), formatErr, expected)
		}
		fields := make([]string, len(expected))
		fmt.Fprint(&wire, 1, " ", len(raw), " ", len(prefix), " ", len(indent))
		for _, b := range append(raw, []byte(prefix+indent)...) {
			fmt.Fprint(&wire, " ", b)
		}
		for i, b := range formatted.Bytes() {
			fmt.Fprint(&wire, " ", b)
			fields[i] = strconv.Itoa(int(b))
		}
		fmt.Fprintln(&wire)
		want = append(want, "ok "+strings.Join(fields, ","))
	}
	add(nil, "", " ", "null")
	add(broken{}, ">", "-", "encode")
	add(make(chan int), ">", "-", "encode")
	add(json.RawMessage(`[1,]`), "", "\t", "encode")
	add([]string{"<", "&"}, ">", "-", "[\n>-\"\\u003c\",\n>-\"\\u0026\"\n>]")
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20_000 {
			x := int64(rng.Uint64())
			y := strconv.FormatInt(x, 10)
			p := []string{"", ">", " "}[rng.Intn(3)]
			d := []string{"", "|", "\t"}[rng.Intn(3)]
			switch rng.Intn(4) {
			case 0:
				add(x, p, d, y)
			case 1:
				add([]int64{x}, p, d, "[\n"+p+d+y+"\n"+p+"]")
			case 2:
				add(map[string]int64{"k": x}, p, d, "{\n"+p+d+"\"k\": "+y+"\n"+p+"}")
			case 3:
				add([2]any{x, broken{}}, p, d, "encode")
			}
		}
	}
	fmt.Fprintln(&wire, "2 4 0 0 110 117 108 108")
	want = append(want, "format")
	for i, got := range check.LeanRows("godiff-json-marshal-indent", len(want), &wire) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d MarshalIndent Go cases and one scripted formatting failure passed\n", len(want)-1)
}
