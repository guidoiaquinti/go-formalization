package main

import (
	"bytes"
	jsonv1 "encoding/json"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var wire bytes.Buffer
	var want []string
	add := func(legacy bool, value any, body string, failed bool) {
		got, err := json.Marshal(value, jsonv1.ReportErrorsWithLegacySemantics(legacy))
		status := "ok"
		flag := 0
		expected := body
		if failed {
			flag, status = 1, "error"
			var semantic *json.SemanticError
			var unsupported *jsonv1.UnsupportedTypeError
			if legacy {
				status, expected = "legacy", ""
				if got != nil || !errors.As(err, &unsupported) {
					log.Fatalf("legacy error: bytes %q, error %v", got, err)
				}
			} else if !errors.As(err, &semantic) {
				log.Fatalf("v2 error: bytes %q, error %v", got, err)
			}
		} else if err != nil {
			log.Fatal(err)
		}
		if string(got) != expected {
			log.Fatalf("value %T: bytes %q, error %v, want %q", value, got, err, expected)
		}
		original := bytes.Clone(got)
		following, err := json.Marshal("separate buffer")
		if err != nil || string(following) != `"separate buffer"` || !bytes.Equal(got, original) {
			log.Fatalf("subsequent marshal changed retained result: %q, %v", got, err)
		}
		var legacyCode int
		if legacy {
			legacyCode = 1
		}
		fmt.Fprint(&wire, legacyCode, " ", flag)
		for _, b := range []byte(body) {
			fmt.Fprint(&wire, " ", b)
		}
		fmt.Fprintln(&wire)
		fields := make([]string, len(expected))
		for i, b := range []byte(expected) {
			fields[i] = strconv.Itoa(int(b))
		}
		encoded := strings.Join(fields, ",")
		if legacy && failed {
			encoded = "-"
		}
		want = append(want, status+"|"+encoded)
	}
	add(false, nil, "null", false)
	add(false, [2]any{7, make(chan int)}, "[7", true)
	add(true, [2]any{7, make(chan int)}, "[7", true)
	add(false, make(chan int), "", true)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20_000 {
			n := int64(rng.Uint64())
			num := strconv.FormatInt(n, 10)
			legacy := rng.Intn(2) == 0
			switch rng.Intn(3) {
			case 0:
				add(legacy, n, num, false)
			case 1:
				add(legacy, []int64{n}, "["+num+"]", false)
			case 2:
				add(legacy, [2]any{n, make(chan int)}, "["+num, true)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-marshal", len(want), &wire) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d JSON v2 Marshal cases passed\n", len(want))
}
