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
			body    string
			err     error
			outcome string
		}{
			{"42", nil, "ok"},
			{"42", sentinel, "callback"},
			{"", errors.ErrUnsupported, "unsupported"},
			{"!", nil, "write"},
		} {
			for generic := range 2 {
				calls, fallback := 0, 0
				fn := func(v int) ([]byte, error) {
					if v != 7 {
						log.Fatalf("callback received %d, want 7", v)
					}
					calls++
					return []byte(tc.body), tc.err
				}
				callback := json.MarshalFunc(fn)
				if generic != 0 {
					callback = json.MarshalFunc(func(v any) ([]byte, error) { return fn(*v.(*int)) })
				}
				next := json.MarshalFunc(func(int) ([]byte, error) {
					fallback++
					return []byte("99"), nil
				})
				got, err := json.Marshal(7, json.WithMarshalers(json.JoinMarshalers(callback, next)),
					jsonv1.ReportErrorsWithLegacySemantics(legacy == 1))
				status := tc.outcome
				if calls != 1 || fallback != 0 {
					log.Fatalf("wrong callback counts: %d / %d", calls, fallback)
				}
				if status == "ok" {
					if err != nil || string(got) != "42" {
						log.Fatalf("success: %q, %v", got, err)
					}
				} else {
					var old *jsonv1.MarshalerError
					var semantic *json.SemanticError
					if legacy == 1 {
						if !errors.As(err, &old) || !strings.Contains(old.Error(), "MarshalFunc") {
							log.Fatalf("expected legacy marshaler error, got %v", err)
						}
						status = "legacy " + status
					} else {
						if !errors.As(err, &semantic) {
							log.Fatalf("expected semantic error, got %v", err)
						}
						status = "semantic " + status
					}
					var syntax *jsontext.SyntacticError
					var legacySyntax *jsonv1.SyntaxError
					switch fixture {
					case 1:
						if !errors.Is(err, sentinel) {
							log.Fatalf("missing original callback error: %v", err)
						}
					case 2:
						if errors.Is(err, errors.ErrUnsupported) || !strings.Contains(err.Error(), "may not return errors.ErrUnsupported") {
							log.Fatalf("wrong non-skipping sentinel result: %v", err)
						}
					case 3:
						if !errors.As(err, &syntax) && !errors.As(err, &legacySyntax) {
							log.Fatalf("missing syntax error: %v", err)
						}
					}
				}
				fmt.Fprintln(&wire, legacy, fixture)
				want = append(want, status)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-marshal-func", len(want), &wire) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d MarshalFunc cases passed\n", len(want))
}
