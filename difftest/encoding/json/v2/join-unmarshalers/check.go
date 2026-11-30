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
		skip := json.UnmarshalFromFunc(func(_ *jsontext.Decoder, _ *int) error {
			calls = append(calls, "skip")
			return errors.ErrUnsupported
		})
		a := json.UnmarshalFunc(func(_ []byte, dst *int) error {
			calls = append(calls, "a")
			*dst = 1
			return nil
		})
		b := json.UnmarshalFunc(func(_ []byte, dst any) error {
			calls = append(calls, "b")
			*dst.(*int) = 2
			return nil
		})
		options := []*json.Unmarshalers{nil, skip, a, json.JoinUnmarshalers(skip, b)}
		sources := make([]*json.Unmarshalers, len(codes))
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
		joined := json.JoinUnmarshalers(sources...)
		var got int
		err := json.Unmarshal([]byte("7"), &got, json.WithUnmarshalers(joined))
		expectedNumber := map[string]int{"7": 7, "a": 1, "b": 2}[expectedValue]
		if err != nil || got != expectedNumber || (joined == nil) != empty ||
			strings.Join(calls, ",") != strings.Join(expectedCalls, ",") {
			log.Fatalf("sources %v: value %d, error %v, calls %v, nil %t", codes, got, err, calls, joined == nil)
		}
		want = append(want, fmt.Sprintf("%t %s|%s", empty, strings.Join(expectedCalls, ","), expectedValue))
		if len(codes) < 4 {
			for code := range options {
				visit(append(codes, code))
			}
		}
	}
	visit(nil)
	for i, got := range check.LeanRows("godiff-json-v2-join-unmarshalers", len(want), &wire) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d JoinUnmarshalers cases passed\n", len(want))
}
