package main

import (
	"bytes"
	jsonv1 "encoding/json"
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
	callbackError := errors.New("callback failed")
	spec := [3][3]string{
		{"singular", "skip", "callback"},
		{"ok", "mutation", "callback"},
		{"singular", "mutation", "callback"},
	}
	for legacy := range 2 {
		for emission, body := range []string{"", "true", "["} {
			for result, returned := range []error{nil, fmt.Errorf("declined: %w", errors.ErrUnsupported), callbackError} {
				calls, fallback := 0, 0
				first := json.MarshalToFunc(func(enc *jsontext.Encoder, value int) error {
					calls++
					if value != 7 {
						log.Fatalf("callback received %d, want 7", value)
					}
					if body != "" {
						token := jsontext.Bool(true)
						if body == "[" {
							token = jsontext.BeginArray
						}
						if err := enc.WriteToken(token); err != nil {
							log.Fatal(err)
						}
					}
					return returned
				})
				next := json.MarshalFunc(func(int) ([]byte, error) {
					fallback++
					return []byte("42"), nil
				})
				output, err := json.Marshal(7, json.WithMarshalers(json.JoinMarshalers(first, next)),
					jsonv1.ReportErrorsWithLegacySemantics(legacy == 1))
				status := spec[emission][result]
				switch status {
				case "ok", "skip":
					expected, expectedFallback := "true", 0
					if status == "skip" {
						expected, expectedFallback = "42", 1
					}
					if err != nil || string(output) != expected || fallback != expectedFallback {
						log.Fatalf("legacy=%d emission=%d result=%d: output=%q error=%v fallback=%d",
							legacy, emission, result, output, err, fallback)
					}
				default:
					var semantic *json.SemanticError
					var old *jsonv1.MarshalerError
					if legacy == 1 {
						if !errors.As(err, &old) || !strings.Contains(old.Error(), "MarshalToFunc") {
							log.Fatalf("expected legacy wrapper, got %v", err)
						}
					} else if !errors.As(err, &semantic) {
						log.Fatalf("expected semantic wrapper, got %v", err)
					}
					if fallback != 0 {
						log.Fatalf("fallback ran after %s", status)
					}
					switch status {
					case "callback":
						if !errors.Is(err, callbackError) {
							log.Fatalf("callback cause lost: %v", err)
						}
					case "mutation":
						if errors.Is(err, errors.ErrUnsupported) || !strings.Contains(err.Error(), "unsupported calls must not read or write any tokens") {
							log.Fatalf("expected mutation error, got %v", err)
						}
					case "singular":
						if !strings.Contains(err.Error(), "exactly one") {
							log.Fatalf("expected singular-value error, got %v", err)
						}
					}
					if legacy == 1 {
						status = "legacy " + status
					} else {
						status = "semantic " + status
					}
				}
				if calls != 1 {
					log.Fatalf("called first marshaler %d times", calls)
				}
				fmt.Fprintln(&wire, legacy, emission, result)
				want = append(want, status)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-marshal-to-func", len(want), &wire) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d MarshalToFunc cases passed\n", len(want))
}
