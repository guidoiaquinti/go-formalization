package main

import (
	"fmt"
	"log"
	"reflect"
	"strconv"
	"strings"
)

func main() {
	cases := []struct {
		method, wantKind string
		kind             reflect.Kind
	}{
		{"", "zero", reflect.Invalid},
		{" \t日本語\n\x00 ", "zero", reflect.Invalid},
		{" reflect.Value.Slice ", "slice", reflect.Slice},
		{"", "int", reflect.Int},
		{"?", "kind-1", reflect.Kind(^uint(0))},
	}
	var noZeroFailures, trimFailures, unsignedFailures int
	for _, c := range cases {
		prefix := "reflect: call of " + c.method + " on "
		want := prefix + c.wantKind + " Value"
		err := &reflect.ValueError{Method: c.method, Kind: c.kind}
		if got := err.Error(); got != want {
			log.Fatalf("method %q kind %d: Go returned %q, want %q", c.method, c.kind, got, want)
		}
		if prefix+c.kind.String()+" Value" != want {
			noZeroFailures++
		}
		if "reflect: call of "+strings.TrimSpace(c.method)+" on "+c.wantKind+" Value" != want {
			trimFailures++
		}
		if c.kind == reflect.Kind(^uint(0)) &&
			prefix+"kind"+strconv.FormatUint(uint64(c.kind), 10)+" Value" != want {
			unsignedFailures++
		}
	}
	if noZeroFailures != 2 || trimFailures != 2 || unsignedFailures != 1 {
		log.Fatalf("unexpected failure counts: zero=%d trim=%d unsigned=%d", noZeroFailures, trimFailures, unsignedFailures)
	}
	fmt.Println("Five ValueError controls passed. Removing zero handling, trimming method text, and printing unsigned fallback failed 2, 2, and 1 cases.")
}
