package main

import (
	"bytes"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"math/rand/v2"
	"reflect"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func status(err error) int {
	switch {
	case err == nil:
		return 0
	case errors.Is(err, io.EOF):
		return 3
	case err.Error() == "gob: attempt to decode into a non-pointer":
		return 1
	case err.Error() == "gob: DecodeValue of unassignable value":
		return 2
	case strings.Contains(err.Error(), "decoding into local type *string, received remote type int"):
		return 4
	default:
		log.Fatalf("unexpected Gob error %q", err)
		return -1
	}
}

func expected(entry, mode int, prior int64, values []int64) string {
	code, result := 0, prior
	switch {
	case entry == 0 && (mode == 2 || mode == 4):
		code = 1
	case mode == 2 || mode == 3:
		code = 2
	case len(values) == 0:
		code = 3
	default:
		switch mode {
		case 0, 4:
			result = values[0]
		case 5:
			code = 4
		}
		values = values[1:]
	}
	parts := []string{fmt.Sprintf("%d:%d", code, result)}
	for i := range 3 {
		if i < len(values) {
			parts = append(parts, fmt.Sprintf("0:%d", values[i]))
		} else {
			parts = append(parts, fmt.Sprintf("3:%d", prior))
		}
	}
	return strings.Join(parts, "|")
}

func observe(entry, mode int, prior int64, data []byte) string {
	dec := gob.NewDecoder(bytes.NewReader(data))
	value := prior
	wrong := "unchanged"
	call := func(target any, v reflect.Value) error {
		if entry == 0 {
			return dec.Decode(target)
		}
		return dec.DecodeValue(v)
	}
	var err error
	switch mode {
	case 0:
		err = call(&value, reflect.ValueOf(&value))
	case 1:
		err = call(nil, reflect.Value{})
	case 2:
		err = call(value, reflect.ValueOf(value))
	case 3:
		var p *int64
		err = call(p, reflect.ValueOf(p))
	case 4:
		err = call(value, reflect.ValueOf(&value).Elem())
	case 5:
		err = call(&wrong, reflect.ValueOf(&wrong))
	}
	if wrong != "unchanged" {
		log.Fatalf("type mismatch or EOF changed destination to %q", wrong)
	}
	parts := []string{fmt.Sprintf("%d:%d", status(err), value)}
	for range 3 {
		value = prior
		err = call(&value, reflect.ValueOf(&value))
		parts = append(parts, fmt.Sprintf("%d:%d", status(err), value))
	}
	return strings.Join(parts, "|")
}

func main() {
	var input strings.Builder
	var wants []string
	appendCase := func(mode int, prior int64, values []int64) {
		var wire bytes.Buffer
		enc := gob.NewEncoder(&wire)
		for _, v := range values {
			if err := enc.Encode(v); err != nil {
				log.Fatal(err)
			}
		}
		for entry := range 2 {
			want := expected(entry, mode, prior, values)
			got := observe(entry, mode, prior, wire.Bytes())
			if got != want {
				log.Fatalf("Go entry=%d mode=%d prior=%d input=%v: got %q, want %q", entry, mode, prior, values, got, want)
			}
			fmt.Fprintf(&input, "%d %d %d", entry, mode, prior)
			for _, v := range values {
				fmt.Fprintf(&input, " %d", v)
			}
			fmt.Fprintln(&input)
			wants = append(wants, want)
		}
	}
	for mode := range 6 {
		for _, values := range [][]int64{nil, {0}, {-1}, {math.MinInt64, math.MaxInt64}, {127, -129}, {128, 256}} {
			appendCase(mode, -11, values)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for i := range 17000 {
			values := make([]int64, rng.IntN(3))
			for j := range values {
				values[j] = int64(rng.Uint64())
			}
			appendCase(i%6, int64(rng.Uint64()), values)
		}
	}
	for i, got := range check.LeanRows("godiff-encoding-gob-decode-entry", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("row %d: Lean returned %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d bounded Gob stream profiles per entry point agreed in Go and Lean\n", len(wants)/2)
}
