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

func status(err error, valid int) string {
	var syntax *jsontext.SyntacticError
	var legacySyntax *jsonv1.SyntaxError
	var semantic *json.SemanticError
	var legacyType *jsonv1.UnmarshalTypeError
	switch {
	case err == nil:
		return "ok"
	case errors.As(err, &syntax), errors.As(err, &legacySyntax):
		return "syntax"
	case errors.As(err, &legacyType):
		return "legacy-type"
	case errors.As(err, &semantic):
		if valid == 0 {
			return "reference"
		}
		return "type"
	case valid == 0:
		var invalid *jsonv1.InvalidUnmarshalError
		if errors.As(err, &invalid) {
			return "reference"
		}
	}
	log.Fatalf("unexpected error: %v", err)
	return ""
}

func main() {
	var input bytes.Buffer
	var want []string
	for legacy := range 2 {
		for valid := range 2 {
			for prefix, token := range []string{"false", "true", `"wrong"`} {
				for suffix, tail := range []string{"", " \t\r\n", " null"} {
					for initial := range 2 {
						value := initial == 1
						var destination any = &value
						if valid == 0 {
							destination = (*bool)(nil)
						}
						err := json.UnmarshalRead(strings.NewReader(token+tail), destination,
							jsonv1.ReportErrorsWithLegacySemantics(legacy == 1))
						expectedValue, expectedStatus := initial == 1, "ok"
						switch {
						case valid == 0:
							expectedStatus = "reference"
						case suffix == 2 && legacy == 1:
							expectedStatus = "syntax"
						case prefix == 2 && legacy == 1:
							expectedStatus = "legacy-type"
						case prefix == 2:
							expectedStatus = "type"
						default:
							expectedValue = prefix == 1
							if suffix == 2 {
								expectedStatus = "syntax"
							}
						}
						if value != expectedValue || status(err, valid) != expectedStatus {
							log.Fatalf("legacy=%d valid=%d input=%q initial=%d: got %t, %v; want %t, %s",
								legacy, valid, token+tail, initial, value, err, expectedValue, expectedStatus)
						}
						fmt.Fprintln(&input, legacy, valid, prefix, suffix, initial)
						valueCode := 0
						if expectedValue {
							valueCode = 1
						}
						want = append(want, fmt.Sprintf("%d %s", valueCode, expectedStatus))
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-unmarshal-read", len(want), &input) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d UnmarshalRead cases passed\n", len(want))
}
