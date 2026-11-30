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

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var wire bytes.Buffer
	var want []string
	for legacy := range 2 {
		for token, body := range []string{"false", "true", `"wrong"`, " "} {
			for trailing, suffix := range []string{"", " null"} {
				if token == 3 && trailing == 1 {
					continue
				}
				for initial := range 2 {
					value := initial == 1
					err := json.Unmarshal([]byte(body+suffix), &value,
						jsonv1.ReportErrorsWithLegacySemantics(legacy == 1))
					expectedValue, expectedStatus := initial, "ok"
					switch {
					case token == 3 || (legacy == 1 && trailing == 1):
						expectedStatus = "syntax"
					case token == 2 && legacy == 1:
						expectedStatus = "legacy-type"
					case token == 2:
						expectedStatus = "type"
					default:
						expectedValue = token
						if trailing == 1 {
							expectedStatus = "syntax"
						}
					}
					var syntax *jsontext.SyntacticError
					var legacySyntax *jsonv1.SyntaxError
					var semantic *json.SemanticError
					var legacyType *jsonv1.UnmarshalTypeError
					var correct bool
					switch expectedStatus {
					case "ok":
						correct = err == nil
					case "syntax":
						if legacy == 0 {
							correct = errors.As(err, &syntax)
							if token == 3 {
								correct = correct && errors.Is(err, io.ErrUnexpectedEOF)
							}
						} else {
							correct = errors.As(err, &legacySyntax)
						}
					case "legacy-type":
						correct = errors.As(err, &legacyType)
					case "type":
						correct = errors.As(err, &semantic)
					}
					if !correct || value != (expectedValue == 1) {
						log.Fatalf("legacy=%d input=%q initial=%d: got %t, %v; want %d, %s",
							legacy, body+suffix, initial, value, err, expectedValue, expectedStatus)
					}
					fmt.Fprintln(&wire, legacy, token, trailing, initial)
					want = append(want, fmt.Sprintf("%d %s", expectedValue, expectedStatus))
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-unmarshal", len(want), &wire) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d encoding/json/v2.Unmarshal cases passed\n", len(want))
}
