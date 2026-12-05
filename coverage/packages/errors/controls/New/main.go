package main

import (
	"errors"
	"fmt"
	"log"
	"strings"
)

func failsContract(newError func(string) error, text string) bool {
	first, second := newError(text), newError(text)
	return first == nil || second == nil || first == second ||
		first.Error() != text || second.Error() != text
}

func main() {
	cache := make(map[string]error)
	interned := func(text string) error {
		if err, ok := cache[text]; ok {
			return err
		}
		err := errors.New(text)
		cache[text] = err
		return err
	}
	normalized := func(text string) error {
		return errors.New(strings.ToValidUTF8(text, "\uFFFD"))
	}
	inputs := []string{"", "literal %s\n\x00", "\xff\x00\xfe", "e\u0301\ufeff"}
	var internedFailures, normalizedFailures int
	for _, text := range inputs {
		if failsContract(errors.New, text) {
			log.Fatalf("errors.New broke the paired-call contract for %q", text)
		}
		if failsContract(interned, text) {
			internedFailures++
		}
		if failsContract(normalized, text) {
			normalizedFailures++
		}
	}
	if internedFailures != 4 || normalizedFailures != 1 {
		log.Fatalf("unexpected control failures: interned=%d, normalized=%d", internedFailures, normalizedFailures)
	}
	fmt.Println("Four errors.New controls passed. Interning identical text failed four cases and replacing malformed UTF-8 failed one.")
}
