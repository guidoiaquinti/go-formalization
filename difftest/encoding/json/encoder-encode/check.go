package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var errWrite = errors.New("writer failed")
var errMarshal = errors.New("marshaler failed")

type broken struct{}

func (broken) MarshalJSON() ([]byte, error) { return nil, errMarshal }

type writer struct {
	calls []string
	fail  bool
	short bool
}

func (w *writer) Write(b []byte) (int, error) {
	w.calls = append(w.calls, string(b))
	if w.fail {
		return 0, errWrite
	}
	if w.short {
		return 0, nil
	}
	return len(b), nil
}

func classify(err error) string {
	switch {
	case err == nil:
		return "ok"
	case err == errWrite:
		return "write"
	case errors.Is(err, errMarshal):
		return "marshal"
	default:
		log.Fatalf("unexpected error: %v", err)
		return ""
	}
}

func main() {
	var wire bytes.Buffer
	var want []string
	for _, tc := range []struct {
		start, fail, flag     int
		first, second, output string
	}{
		{0, 0, 0, "ok", "ok", "1\n2\n"},
		{0, 0, 1, "marshal", "ok", "2\n"},
		{0, 1, 0, "write", "write", "1\n"},
		{1, 0, 1, "write", "write", ""},
		{0, 0, 2, "ok", "ok", "[\n>-1\n>]\n2\n"},
	} {
		w := new(writer)
		enc := json.NewEncoder(w)
		if tc.start != 0 {
			w.fail = true
			if err := enc.Encode(0); err != errWrite {
				log.Fatalf("priming error: %v", err)
			}
			w.calls = nil
		}
		w.fail = tc.fail != 0
		var value any = 1
		if tc.flag == 1 {
			value = broken{}
		}
		if tc.flag == 2 {
			value = []int{1}
			w.short = true
			enc.SetIndent(">", "-")
		}
		first := classify(enc.Encode(value))
		enc.SetIndent("", "")
		w.fail = false
		second := classify(enc.Encode(2))
		if first != tc.first || second != tc.second || strings.Join(w.calls, "") != tc.output ||
			(tc.flag == 2 && (len(w.calls) != 2 || w.calls[0] != "[\n>-1\n>]\n")) {
			log.Fatalf("fixture %+v: errors %s %s, calls %q", tc, first, second, w.calls)
		}
		fmt.Fprintln(&wire, tc.start, tc.flag, tc.fail)
		fields := make([]string, len(tc.output))
		for i, b := range []byte(tc.output) {
			fields[i] = strconv.Itoa(int(b))
		}
		want = append(want, tc.first+" "+tc.second+"|"+strings.Join(fields, ","))
	}
	for i, got := range check.LeanRows("godiff-json-encoder-encode", len(want), &wire) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d Encoder.Encode sequences passed\n", len(want))
}
