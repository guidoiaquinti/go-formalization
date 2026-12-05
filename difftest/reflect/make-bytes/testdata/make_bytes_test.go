package reflect_test

import (
	"bytes"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

type leanMakeBytesSource int
type leanMakeByte uint8
type leanMakeNamedBytes []byte
type leanMakeNamedByteSlice []leanMakeByte

func TestGoLeanMakeBytes(t *testing.T) {
	targets := []reflect.Type{reflect.TypeFor[[]byte](), reflect.TypeFor[leanMakeNamedBytes](),
		reflect.TypeFor[[]leanMakeByte](), reflect.TypeFor[leanMakeNamedByteSlice]()}
	shapes := []reflect.Value{
		reflect.ValueOf(1),
		reflect.ValueOf(new(int)).Elem(),
		reflect.ValueOf(&struct{ hidden int }{1}).Elem().Field(0),
		reflect.ValueOf(&struct{ leanMakeBytesSource }{1}).Elem().Field(0),
	}
	payloads := []string{
		"", "Encoder", "go/shape", " name ", "a\x00b", "a\n\tb", "節",
		"é", "e\u0301", "🙂", "\xff\xfe", "\xed\xa0\x80", strings.Repeat("name", 64),
		"<nil>", "\x00\x01\xff", "two bytes",
	}
	for value := range 256 {
		payloads = append(payloads, string([]byte{byte(value)}))
	}
	var rows strings.Builder
	record := func(payload string, nilSlice bool, offset, spare int) {
		t.Helper()
		for mode, source := range shapes {
			ro, wantFlags := 0, uint(151)
			if mode >= 2 {
				ro, wantFlags = 1, 183
			}
			for id, target := range targets {
				var backing, view []byte
				nilCode := 1
				if !nilSlice {
					nilCode = 0
					backing = bytes.Repeat([]byte{0xac}, offset+len(payload)+spare)
					copy(backing[offset:], payload)
					view = backing[offset : offset+len(payload)]
				}
				result, flags := reflect.GoLeanMakeBytes(source, view, target)
				if result.Type() != target || result.Kind() != reflect.Slice || result.IsNil() != nilSlice ||
					result.Len() != len(view) || result.Cap() != cap(view) || result.CanAddr() || result.CanSet() ||
					result.CanInterface() != (ro == 0) || flags != wantFlags || string(result.Bytes()) != payload {
					t.Fatalf("mode=%d target=%v payload=%q: got type=%v flags=%#x",
						mode, target, payload, result.Type(), flags)
				}
				if got := result.Slice(0, cap(view)).Bytes(); !bytes.Equal(got, view[:cap(view)]) {
					t.Fatal("resliced result differs from the original backing range")
				}
				backingID := 1 + mode*len(targets) + id
				fmt.Fprintf(&rows, "%d %d %d %d %d %d %d", id, ro, nilCode, backingID, offset, len(view), cap(view))
				for _, b := range backing {
					fmt.Fprint(&rows, " ", b)
				}
				fmt.Fprintf(&rows, "|%d %d %d %d %d", id, flags, nilCode, result.Len(), result.Cap())
				for _, b := range result.Bytes() {
					fmt.Fprint(&rows, " ", b)
				}
				fmt.Fprint(&rows, ";")
				if len(view) > 0 {
					view[0] ^= 0xff
					if result.Index(0).Uint() != uint64(view[0]) {
						t.Fatal("result did not observe a write to its source backing slice")
					}
				}
				for _, b := range result.Bytes() {
					fmt.Fprint(&rows, " ", b)
				}
				fmt.Fprintln(&rows)
				if ro == 0 && len(view) > 0 {
					result.Index(0).SetUint(0x5a)
					if view[0] != 0x5a {
						t.Fatal("original slice did not observe a write through the result")
					}
				}
			}
		}
	}
	record("", true, 0, 0)
	for _, text := range payloads {
		record(text, false, 0, 0)
		record(text, false, 0, 2)
		record(text, false, 2, 2)
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_MAKE_BYTES"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
