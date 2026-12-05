package reflect_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"reflect"
	"strings"
	"testing"
)

type leanCvtByteText string
type leanCvtByteSlice []byte
type leanCvtByteAlias uint8
type leanCvtNamedByteSlice []leanCvtByteAlias

func TestGoLeanCvtStringBytes(t *testing.T) {
	targets := []reflect.Type{
		reflect.TypeFor[[]byte](), reflect.TypeFor[leanCvtByteSlice](), reflect.TypeFor[leanCvtNamedByteSlice](),
	}
	var rows strings.Builder
	record := func(s string, mode, target int) {
		t.Helper()
		value := reflect.ValueOf(s)
		switch mode {
		case 1:
			value = reflect.ValueOf(leanCvtByteText(s))
		case 2:
			value = reflect.ValueOf(&s).Elem()
		case 3:
			value = reflect.ValueOf(&struct{ hidden string }{s}).Elem().Field(0)
		case 4:
			value = reflect.ValueOf(&struct{ leanCvtByteText }{leanCvtByteText(s)}).Elem().Field(0)
		}
		readOnly := mode >= 3
		out, normalized := reflect.GoLeanCvtStringBytes(value, targets[target])
		if !normalized || out.Type() != targets[target] || out.CanInterface() == readOnly ||
			out.CanAddr() || out.CanSet() || out.IsNil() || string(out.Bytes()) != s {
			t.Fatalf("conversion of %q, mode %d, target %v: got %q with type=%v readOnly=%t addressable=%t nil=%t",
				s, mode, targets[target], out.Bytes(), out.Type(), !out.CanInterface(), out.CanAddr(), out.IsNil())
		}
		flag := 0
		if readOnly {
			flag = 1
		}
		fmt.Fprintf(&rows, "%d %d", target, flag)
		for i := range len(s) {
			fmt.Fprintf(&rows, " %d", s[i])
		}
		fmt.Fprintf(&rows, "|%d %d 0 0", target, flag)
		for _, b := range out.Bytes() {
			fmt.Fprintf(&rows, " %d", b)
		}
		fmt.Fprintln(&rows)
		if !readOnly && len(s) != 0 {
			out.Bytes()[0] ^= 0xff
			other, _ := reflect.GoLeanCvtStringBytes(value, targets[target])
			if value.String() != s || string(other.Bytes()) != s {
				t.Fatal("changing the result changed the source or a subsequent conversion")
			}
		}
	}
	for _, s := range []string{"", "\x00", "ASCII", "é🪿", "\xff\x80", "\xc0\x80", "abc\x00def"} {
		for mode := range 5 {
			for target := range targets {
				record(s, mode, target)
			}
		}
	}
	for b := range 256 {
		record(string([]byte{byte(b)}), b%5, b%len(targets))
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17000 {
			s := make([]byte, random.IntN(33))
			for i := range s {
				s[i] = byte(random.Uint64())
			}
			record(string(s), random.IntN(5), random.IntN(len(targets)))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_CVT_STRING_BYTES"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
