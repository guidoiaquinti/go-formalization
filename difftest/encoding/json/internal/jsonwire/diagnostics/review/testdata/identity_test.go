package jsonwire

import (
	"testing"
	"unsafe"
)

func TestGoLeanJSONWireDiagnosticsIndependent(t *testing.T) {
	t.Run("literal", TestGoLeanJSONWireDiagnostics)
	t.Run("emptyPrefixIdentity", func(t *testing.T) {
		b := []byte("x\"\\\"\"")
		in := b[1:]
		got := TrimSuffixString(in)
		if len(got) != 0 || cap(got) != cap(in) || unsafe.SliceData(got) != &b[1] {
			t.Fatalf("trim changed the empty prefix address or capacity: len=%d cap=%d", len(got), cap(got))
		}
	})
}
