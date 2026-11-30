package main

import (
	"bytes"
	jsonv1 "encoding/json"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var errWrite = errors.New("fixture writer rejected suffix")

type writer struct {
	buffer bytes.Buffer
	limit  int
	calls  int
}

func (w *writer) Write(b []byte) (int, error) {
	w.calls++
	n := min(len(b), w.limit)
	_, _ = w.buffer.Write(b[:n])
	w.limit -= n
	if n < len(b) {
		return n, errWrite
	}
	return n, nil
}

func main() {
	var input bytes.Buffer
	var want []string
	for legacy := range 2 {
		for fixture, tc := range []struct {
			value       any
			limit       int
			out, status string
		}{
			{[]int{7, 8}, 8, "P:[7,8]", "ok"},
			{[]int{7, 8}, 2, "P:[7", "write"},
			{[2]any{7, make(chan int)}, 8, "P:", "type"},
			{[]int{7, 8}, 0, "P:", "write"},
		} {
			w := writer{limit: tc.limit}
			w.buffer.WriteString("P:")
			err := json.MarshalWrite(&w, tc.value, jsonv1.ReportErrorsWithLegacySemantics(legacy == 1))
			status := "ok"
			var semantic *json.SemanticError
			var unsupported *jsonv1.UnsupportedTypeError
			switch {
			case errors.Is(err, errWrite):
				status = "write"
			case errors.As(err, &unsupported):
				status = "legacy type"
			case errors.As(err, &semantic):
				status = "type"
			case err != nil:
				log.Fatalf("unexpected error %v", err)
			}
			expected := tc.status
			if legacy == 1 && expected == "type" {
				expected = "legacy type"
			}
			if w.buffer.String() != tc.out || status != expected || (w.calls == 0) != (fixture == 2) {
				log.Fatalf("fixture %d, legacy %d: bytes %q, calls %d, error %v, want %q and %s",
					fixture, legacy, w.buffer.String(), w.calls, err, tc.out, expected)
			}
			fmt.Fprintln(&input, legacy, fixture)
			want = append(want, expected+"|"+tc.out)
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-marshal-write", len(want), &input) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d MarshalWrite cases passed\n", len(want))
}
