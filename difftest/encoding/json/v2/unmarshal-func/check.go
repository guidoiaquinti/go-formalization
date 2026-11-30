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
	sentinel := errors.New("callback failed")
	for legacy := range 2 {
		for fixture, tc := range []struct {
			source, status string
			err            error
		}{
			{"42", "ok", nil},
			{"42", "callback", sentinel},
			{"42", "unsupported", errors.ErrUnsupported},
			{"!", "syntax", nil},
		} {
			for generic := range 2 {
				calls, fallback := 0, 0
				fn := func(b []byte, dst *int) error {
					if string(b) != "42" || *dst != 7 {
						log.Fatalf("wrong callback input: %q, %d", b, *dst)
					}
					calls++
					*dst = 42
					return tc.err
				}
				callback := json.UnmarshalFunc(fn)
				if generic != 0 {
					callback = json.UnmarshalFunc(func(b []byte, dst any) error { return fn(b, dst.(*int)) })
				}
				next := json.UnmarshalFunc(func(_ []byte, dst *int) error {
					fallback++
					*dst = 99
					return nil
				})
				value := 7
				err := json.Unmarshal([]byte(tc.source), &value,
					json.WithUnmarshalers(json.JoinUnmarshalers(callback, next)),
					jsonv1.ReportErrorsWithLegacySemantics(legacy == 1))
				expected, status := 42, tc.status
				var semantic *json.SemanticError
				switch fixture {
				case 0:
					if err != nil {
						log.Fatal(err)
					}
				case 1, 2:
					wrapped := errors.As(err, &semantic)
					if err == nil || wrapped != (legacy == 0) ||
						(fixture == 1 && (!errors.Is(err, sentinel) || legacy == 1 && err != sentinel)) ||
						(fixture == 2 && (errors.Is(err, errors.ErrUnsupported) ||
							!strings.Contains(err.Error(), "may not return errors.ErrUnsupported"))) {
						log.Fatalf("fixture %d, legacy %d: wrong callback error %v", fixture, legacy, err)
					}
					if legacy == 1 {
						status = "legacy " + status
					} else {
						status = "semantic " + status
					}
				case 3:
					expected = 7
					var syntax *jsontext.SyntacticError
					var legacySyntax *jsonv1.SyntaxError
					if !errors.As(err, &syntax) && !errors.As(err, &legacySyntax) {
						log.Fatalf("expected syntax failure, got %v", err)
					}
				}
				expectedCalls := 1
				if fixture == 3 {
					expectedCalls = 0
				}
				if calls != expectedCalls || fallback != 0 || value != expected {
					log.Fatalf("fixture %d: calls %d/%d, value %d, want %d", fixture, calls, fallback, value, expected)
				}
				fmt.Fprintln(&wire, legacy, fixture)
				want = append(want, fmt.Sprintf("%s %d", status, expected))
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-unmarshal-func", len(want), &wire) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d UnmarshalFunc cases passed\n", len(want))
}
