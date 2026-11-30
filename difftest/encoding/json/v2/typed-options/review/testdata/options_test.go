package json

import (
	"encoding/json/internal"
	"encoding/json/internal/jsonflags"
	"encoding/json/internal/jsonopts"
	"fmt"
	"testing"
)

func TestGoLeanTypedOptionsIndependent(t *testing.T) {
	marshalCalls, unmarshalCalls := 0, 0
	mp := MarshalFunc(func(v int) ([]byte, error) {
		marshalCalls++
		return []byte(fmt.Sprint(v + 3)), nil
	})
	up := UnmarshalFunc(func(b []byte, v *int) error {
		unmarshalCalls++
		if string(b) != "17" {
			return fmt.Errorf("unexpected fixture bytes %q", b)
		}
		*v = 42
		return nil
	})
	m, okM := WithMarshalers(mp).(*marshalersOption)
	u, okU := WithUnmarshalers(up).(*unmarshalersOption)
	mnil, okMNil := WithMarshalers(nil).(*marshalersOption)
	unil, okUNil := WithUnmarshalers(nil).(*unmarshalersOption)
	if !okM || !okU || !okMNil || !okUNil || (*Marshalers)(m) != mp || (*Unmarshalers)(u) != up || mnil != nil || unil != nil {
		t.Fatal("wrapper changed the dynamic type or pointer")
	}
	m.JSONOptions(internal.NotForPublicUse{})
	u.JSONOptions(internal.NotForPublicUse{})
	mnil.JSONOptions(internal.NotForPublicUse{})
	unil.JSONOptions(internal.NotForPublicUse{})
	if marshalCalls != 0 || unmarshalCalls != 0 {
		t.Fatal("marker invoked callback")
	}
	got, err := Marshal(14, m)
	if err != nil || string(got) != "17" || marshalCalls != 1 {
		t.Fatalf("marshal callback no longer installed: %q %v %d", got, err, marshalCalls)
	}
	var result int
	if err := Unmarshal([]byte("17"), &result, u); err != nil || result != 42 || unmarshalCalls != 1 {
		t.Fatalf("unmarshal callback no longer installed: %d %v %d", result, err, unmarshalCalls)
	}

	before := jsonopts.Struct{
		CoderValues:  jsonopts.CoderValues{Indent: "\t", IndentPrefix: "keep", ByteLimit: 501, DepthLimit: 27},
		ArshalValues: jsonopts.ArshalValues{Marshalers: mp, Unmarshalers: up, Format: "keep"},
	}
	before.Flags.Presence = uint64(jsonflags.Deterministic | jsonflags.EscapeForHTML)
	before.Flags.Values = uint64(jsonflags.EscapeForHTML)
	get := jsonopts.GetUnknownOption
	join := jsonopts.JoinUnknownOption
	if v, ok := get(before, m); ok || v != (*Marshalers)(nil) {
		t.Fatalf("unflagged marshalers were reported present: (%T,%v)", v, ok)
	}
	if v, ok := get(before, u); ok || v != (*Unmarshalers)(nil) {
		t.Fatalf("unflagged unmarshalers were reported present: (%T,%v)", v, ok)
	}
	presentFalse := before
	presentFalse.Flags.Presence |= uint64(jsonflags.Marshalers | jsonflags.Unmarshalers)
	if v, ok := get(presentFalse, mnil); !ok || v != mp {
		t.Fatal("marshalers lookup ignored presence when value bit was clear")
	}
	if v, ok := get(presentFalse, unil); !ok || v != up {
		t.Fatal("unmarshalers lookup ignored presence when value bit was clear")
	}
	for _, order := range [][]Options{{mnil, u}, {u, mnil}} {
		after := join(join(presentFalse, order[0]), order[1])
		expected := presentFalse
		expected.Flags.Values |= uint64(jsonflags.Marshalers | jsonflags.Unmarshalers)
		expected.Marshalers = (*Marshalers)(nil)
		if after != expected || presentFalse.Marshalers != mp || presentFalse.Unmarshalers != up {
			t.Fatal("typed join did not preserve unrelated fields, or changed its input")
		}
		if v, ok := get(after, m); !ok || v != (*Marshalers)(nil) {
			t.Fatalf("typed nil override was lost: (%T,%v)", v, ok)
		}
	}
}
