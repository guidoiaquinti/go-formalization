package reflect_test

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestGoLeanNewNameControl(t *testing.T) {
	fixtures := []struct {
		name, tag          string
		exported, embedded bool
		want               []byte
	}{
		{"", "", false, false, []byte{0, 0}},
		{"", "", true, true, []byte{9, 0}},
		{"Ω", "t", true, false, []byte{3, 2, 0xce, 0xa9, 1, 't'}},
		{"A\x00B", "\xff", false, true, []byte{10, 3, 'A', 0, 'B', 1, 0xff}},
		{strings.Repeat("x", 127), "", false, false, append([]byte{0, 0x7f}, bytes.Repeat([]byte{'x'}, 127)...)},
		{strings.Repeat("x", 128), "", false, true, append([]byte{8, 0x80, 1}, bytes.Repeat([]byte{'x'}, 128)...)},
		{"", strings.Repeat("t", 16384), true, true, append([]byte{11, 0, 0x80, 0x80, 1}, bytes.Repeat([]byte{'t'}, 16384)...)},
		{strings.Repeat("x", 16383), "", true, false, append([]byte{1, 0xff, 0x7f}, bytes.Repeat([]byte{'x'}, 16383)...)},
	}
	for mode, wantFailures := range []int{0, 4, 5, 3} {
		failures := 0
		for _, w := range fixtures {
			got, fresh := reflect.GoLeanNewName(w.name, w.tag, w.exported, w.embedded)
			switch mode {
			case 1:
				got[0] &^= 8
			case 2:
				if w.tag == "" {
					got = append(got, 0)
				}
			case 3:
				// Only the copied observation is rebuilt. The runtime descriptor is untouched.
				encoded := []byte{got[0], byte(len(w.name) & 127)}
				encoded = append(encoded, w.name...)
				if w.tag != "" {
					encoded = append(encoded, byte(len(w.tag)&127))
					encoded = append(encoded, w.tag...)
				}
				got = encoded
			}
			if !fresh || !bytes.Equal(got, w.want) {
				failures++
				if mode == 0 {
					t.Logf("lengths %d,%d: encoding or allocation mismatch", len(w.name), len(w.tag))
				}
			}
		}
		if failures != wantFailures {
			t.Errorf("mode %d: %d failures, want %d", mode, failures, wantFailures)
		}
	}
}
