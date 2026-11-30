package main

import (
	"bytes"
	jsonv1 "encoding/json"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var wire bytes.Buffer
	var want []string
	sentinel := errors.New("callback failed")
	spec := [4][3]string{
		{"singular", "fallback", "callback"},
		{"ok", "mutation", "callback"},
		{"singular", "mutation", "callback"},
		{"eof", "eof", "eof"},
	}
	for legacy := range 2 {
		for consumption, source := range []string{"true 42", "true 42", "[true] 42", " "} {
			for result, returned := range []error{nil, fmt.Errorf("declined: %w", errors.ErrUnsupported), sentinel} {
				calls, fallback := 0, 0
				value := 7
				first := json.UnmarshalFromFunc(func(dec *jsontext.Decoder, dest *int) error {
					calls++
					if dest != &value {
						log.Fatal("callback received the wrong destination")
					}
					if consumption == 1 || consumption == 2 {
						if _, err := dec.ReadToken(); err != nil {
							log.Fatal(err)
						}
					}
					return returned
				})
				next := json.UnmarshalFunc(func(input []byte, dest *int) error {
					fallback++
					if string(input) != "true" {
						log.Fatalf("unexpected fallback input %q", input)
					}
					*dest = 99
					return nil
				})
				dec := jsontext.NewDecoder(strings.NewReader(source))
				err := json.UnmarshalDecode(dec, &value, json.WithUnmarshalers(json.JoinUnmarshalers(first, next)),
					jsonv1.ReportErrorsWithLegacySemantics(legacy == 1))
				status := spec[consumption][result]
				wantCalls, wantFallback, wantValue := 1, 0, 7
				switch status {
				case "eof":
					wantCalls = 0
					if err != io.EOF {
						log.Fatalf("expected EOF, got %v", err)
					}
				case "ok", "fallback":
					if status == "fallback" {
						wantFallback, wantValue = 1, 99
					}
					if err != nil {
						log.Fatal(err)
					}
				default:
					var semantic *json.SemanticError
					if err == nil || errors.As(err, &semantic) != (legacy == 0) {
						log.Fatalf("unexpected error wrapping: %v", err)
					}
					switch status {
					case "singular":
						if !strings.Contains(err.Error(), "exactly one") {
							log.Fatalf("expected singular-value error, got %v", err)
						}
					case "mutation":
						if errors.Is(err, errors.ErrUnsupported) || !strings.Contains(err.Error(), "unsupported calls must not read or write any tokens") {
							log.Fatalf("expected mutation error, got %v", err)
						}
					case "callback":
						if !errors.Is(err, sentinel) || (legacy == 1 && err != sentinel) {
							log.Fatalf("callback cause lost or unexpectedly wrapped: %v", err)
						}
					}
					if legacy == 0 {
						status = "semantic " + status
					}
				}
				if calls != wantCalls || fallback != wantFallback || value != wantValue {
					log.Fatalf("legacy=%d consumption=%d result=%d: calls=%d fallback=%d value=%d",
						legacy, consumption, result, calls, fallback, value)
				}
				if consumption != 3 && (legacy == 1 || err == nil) {
					var following int
					if err := json.UnmarshalDecode(dec, &following); err != nil || following != 42 {
						log.Fatalf("expected following value 42, got %d, %v", following, err)
					}
				}
				fmt.Fprintln(&wire, legacy, consumption, result)
				want = append(want, status)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-unmarshal-from-func", len(want), &wire) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d UnmarshalFromFunc cases passed\n", len(want))
}
