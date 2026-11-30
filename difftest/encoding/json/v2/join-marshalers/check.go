package main

import (
	"bytes"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var wire bytes.Buffer
	var want []string
	var visit func([]int)
	visit = func(codes []int) {
		var calls []string
		skip := json.MarshalToFunc(func(_ *jsontext.Encoder, _ int) error {
			calls = append(calls, "skip")
			return errors.ErrUnsupported
		})
		a := json.MarshalFunc(func(_ int) ([]byte, error) {
			calls = append(calls, "a")
			return []byte(`"a"`), nil
		})
		b := json.MarshalFunc(func(_ any) ([]byte, error) {
			calls = append(calls, "b")
			return []byte(`"b"`), nil
		})
		options := []*json.Marshalers{nil, skip, a, json.JoinMarshalers(skip, b)}
		sources := make([]*json.Marshalers, len(codes))
		var expectedCalls []string
		expectedValue, empty := "7", true
		fmt.Fprint(&wire, 0)
		for i, code := range codes {
			fmt.Fprint(&wire, " ", code)
			sources[i] = options[code]
			empty = empty && code == 0
			if expectedValue != "7" {
				continue
			}
			switch code {
			case 1:
				expectedCalls = append(expectedCalls, "skip")
			case 2:
				expectedCalls = append(expectedCalls, "a")
				expectedValue = "a"
			case 3:
				expectedCalls = append(expectedCalls, "skip", "b")
				expectedValue = "b"
			}
		}
		fmt.Fprintln(&wire)
		joined := json.JoinMarshalers(sources...)
		got, err := json.Marshal(7, json.WithMarshalers(joined))
		raw := expectedValue
		if raw != "7" {
			raw = `"` + raw + `"`
		}
		if err != nil || string(got) != raw || (joined == nil) != empty ||
			strings.Join(calls, ",") != strings.Join(expectedCalls, ",") {
			log.Fatalf("sources %v: bytes %q, error %v, calls %v, nil %t", codes, got, err, calls, joined == nil)
		}
		want = append(want, fmt.Sprintf("%t %s|%s", empty, strings.Join(expectedCalls, ","), expectedValue))
		if len(codes) < 4 {
			for code := range options {
				visit(append(codes, code))
			}
		}
	}
	visit(nil)
	for i, got := range check.LeanRows("godiff-json-v2-join-marshalers", len(want), &wire) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d JoinMarshalers cases passed\n", len(want))
}
