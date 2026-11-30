package main

import (
	"bytes"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"log"
	"reflect"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var wire bytes.Buffer
	var want []string
	kinds := []struct {
		kind jsontext.Kind
		name string
	}{
		{0, ""}, {'n', "null"}, {'t', "boolean"}, {'f', "boolean"}, {'"', "string"},
		{'0', "number"}, {'{', "object"}, {'}', "object"}, {'[', "array"}, {']', "array"},
		{'?', ""},
	}
	modal := "cannot"
	modalCode := 0
	if got := (&json.SemanticError{}).Error(); got == "json: unable to handle" {
		modal, modalCode = "unable to", 1
	} else if got != "json: cannot handle" {
		log.Fatalf("unrecognized modal in %q", got)
	}
	for _, kind := range kinds {
		for _, size := range []int{0, 1, 99, 100, 101} {
			for typeCode, typ := range []reflect.Type{nil, reflect.TypeFor[int]()} {
				for pointerCode, pointer := range []jsontext.Pointer{"", "/a~1b"} {
					for _, offset := range []int64{-1, 0, 1} {
						for causeCode, cause := range []error{nil, errors.New("detail")} {
							raw := strings.Repeat("7", size)
							err := &json.SemanticError{JSONKind: kind.kind, JSONValue: jsontext.Value(raw),
								GoType: typ, JSONPointer: pointer, ByteOffset: offset, Err: cause}
							expected := "json: " + modal + " handle"
							if kind.name != "" {
								expected += " JSON " + kind.name
							}
							if size == 1 || size == 99 {
								expected += " " + raw
							}
							if typ != nil {
								if kind.name != "" {
									expected += " with"
								}
								expected += " Go int"
							}
							if pointer != "" {
								expected += " within " + strconv.Quote(string(pointer))
							} else if offset == 1 {
								expected += " after offset 1"
							}
							if cause != nil {
								expected += ": detail"
							}
							if got := err.Error(); got != expected {
								log.Fatalf("kind=%d size=%d type=%d pointer=%d offset=%d cause=%d: got %q, want %q",
									kind.kind, size, typeCode, pointerCode, offset, causeCode, got, expected)
							}
							fmt.Fprintln(&wire, modalCode, byte(kind.kind), size, typeCode, pointerCode, offset, causeCode)
							want = append(want, expected)
						}
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-semantic-error-error", len(want), &wire) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d SemanticError.Error cases passed with modal %q\n", len(want), modal)
}
