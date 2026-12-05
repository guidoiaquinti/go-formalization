package reflect_test

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

type leanCvtByte uint8
type leanCvtNamedBytes []byte
type leanCvtNamedByteSlice []leanCvtByte
type leanCvtByteText string
type leanCvtOtherByteText string

func TestGoLeanCvtBytesString(t *testing.T) {
	sources := []reflect.Type{reflect.TypeFor[[]byte](), reflect.TypeFor[leanCvtNamedBytes](),
		reflect.TypeFor[[]leanCvtByte](), reflect.TypeFor[leanCvtNamedByteSlice]()}
	targets := []reflect.Type{reflect.TypeFor[string](), reflect.TypeFor[leanCvtByteText](),
		reflect.TypeFor[leanCvtOtherByteText]()}
	payloads := [][]byte{
		nil, {}, []byte("plain"), []byte("outer spaces "), []byte("a\x00b"), []byte("\n\t"),
		[]byte("節"), []byte("e\u0301"), []byte("é"), []byte("🙂"), {0xff, 0xc0, 0x80},
		{0xed, 0xa0, 0x80}, []byte(strings.Repeat("bytes", 64)), {0, 1, 0xff, 0},
	}
	for value := range 256 {
		payloads = append(payloads, []byte{byte(value)})
	}
	var rows strings.Builder
	record := func(payload []byte, source, mode, target int) {
		t.Helper()
		base := reflect.Zero(sources[source])
		if payload != nil {
			base = reflect.MakeSlice(sources[source], len(payload), len(payload))
			for i, b := range payload {
				base.Index(i).SetUint(uint64(b))
			}
		}
		value := base
		switch mode {
		case 1:
			value = reflect.New(base.Type()).Elem()
			value.Set(base)
		case 2:
			value = reflect.ValueOf(&struct{ hidden []byte }{base.Bytes()}).Elem().Field(0)
		case 3:
			value = reflect.ValueOf(&struct{ leanCvtNamedBytes }{leanCvtNamedBytes(base.Bytes())}).Elem().Field(0)
		}
		result, normalized := reflect.GoLeanCvtBytesString(value, targets[target])
		expected := string(payload)
		readOnly := mode >= 2
		got := result.String()
		if got != expected || result.Type() != targets[target] || result.Kind() != reflect.String ||
			result.CanInterface() == readOnly || result.CanAddr() || result.CanSet() || !normalized {
			t.Fatalf("source=%d mode=%d target=%d: got %q with type=%v, CanInterface=%t, CanAddr=%t",
				source, mode, target, got, result.Type(), result.CanInterface(), result.CanAddr())
		}
		for i, b := range payload {
			base.Index(i).SetUint(uint64(b ^ 0xff))
		}
		if result.String() != expected {
			t.Fatalf("source=%d mode=%d: string changed after mutating the source backing slice", source, mode)
		}

		ro, nilSlice := 0, 0
		if readOnly {
			ro = 1
		}
		if payload == nil {
			nilSlice = 1
		}
		fmt.Fprintf(&rows, "%d %d %d", target, ro, nilSlice)
		for _, b := range payload {
			fmt.Fprint(&rows, " ", b)
		}
		fmt.Fprintf(&rows, "|%d %d 0", target, ro)
		for index := range len(got) {
			fmt.Fprint(&rows, " ", got[index])
		}
		fmt.Fprintln(&rows)
	}
	for _, payload := range payloads {
		for mode := range 4 {
			for source := range sources {
				if mode >= 2 && source != 0 {
					continue
				}
				for target := range targets {
					record(payload, source, mode, target)
				}
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_CVT_BYTES_STRING"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
