package json

import (
	"bufio"
	"encoding/gob"
	"encoding/json/internal"
	"encoding/json/internal/jsonflags"
	"encoding/json/internal/jsonopts"
	"fmt"
	"io"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func typedOptionSnapshot[Coder any](a *typedArshalers[Coder]) string {
	if a == nil {
		return "nil"
	}
	cached := 0
	a.fncCache.Range(func(key, value any) bool { cached++; return true })
	var result strings.Builder
	fmt.Fprintf(&result, "%t:%d:", a.fromAny, cached)
	for _, entry := range a.fncVals {
		fmt.Fprintf(&result, "%v:%t:%d;", entry.typ, entry.maySkip, reflect.ValueOf(entry.fnc).Pointer())
	}
	return result.String()
}

func TestGoLeanTypedOptions(t *testing.T) {
	mp := []*Marshalers{nil, MarshalFunc(func(bool) ([]byte, error) { return []byte("true"), nil }),
		MarshalFunc(func(int) ([]byte, error) { return []byte("11"), nil }), new(Marshalers)}
	up := []*Unmarshalers{nil, UnmarshalFunc(func([]byte, *bool) error { return nil }),
		UnmarshalFunc(func([]byte, *int) error { return nil }), new(Unmarshalers)}
	f, err := os.Open(os.Getenv("GOLEAN_JSONV2_TYPED_OPTIONS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for i := 0; ; i++ {
		var r struct {
			BeforeM, BeforeU, M, U, Order int
			Want                          string
		}
		if err := dec.Decode(&r); err == io.EOF && i == 800 {
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		m, u := WithMarshalers(mp[r.M]), WithUnmarshalers(up[r.U])
		castM, okM := m.(*marshalersOption)
		castU, okU := u.(*unmarshalersOption)
		if !okM || !okU {
			t.Fatalf("row %d: wrong wrapper types", i)
		}
		idM := func(v *Marshalers) int { return slices.Index(mp, v) }
		idU := func(v *Unmarshalers) int { return slices.Index(up, v) }
		beforeM, beforeU := idM((*Marshalers)(castM)), idU((*Unmarshalers)(castU))
		if beforeM < 0 || beforeU < 0 {
			t.Fatalf("row %d: wrapper changed pointer", i)
		}
		// Marker invocation is also valid on the typed nil pointer.
		markerM, markerU := typedOptionSnapshot((*Marshalers)(castM)), typedOptionSnapshot((*Unmarshalers)(castU))
		castM.JSONOptions(internal.NotForPublicUse{})
		castU.JSONOptions(internal.NotForPublicUse{})
		if typedOptionSnapshot((*Marshalers)(castM)) != markerM ||
			typedOptionSnapshot((*Unmarshalers)(castU)) != markerU {
			t.Fatalf("row %d: option marker changed state", i)
		}
		var before jsonopts.Struct
		before.Flags.Set(jsonflags.Deterministic | 1)
		if r.BeforeM >= 0 {
			before.Flags.Set(jsonflags.Marshalers | 1)
			before.Marshalers = mp[r.BeforeM]
		}
		if r.BeforeU >= 0 {
			before.Flags.Set(jsonflags.Unmarshalers | 1)
			before.Unmarshalers = up[r.BeforeU]
		}
		read := func(opts jsonopts.Struct, query Options) string {
			v, found := jsonopts.GetUnknownOption(opts, query)
			var id int
			switch typed := v.(type) {
			case *Marshalers:
				id = idM(typed)
			case *Unmarshalers:
				id = idU(typed)
			default:
				t.Fatalf("row %d: wrong hook lookup type %T", i, v)
			}
			if id < 0 {
				t.Fatalf("row %d: wrong lookup identity", i)
			}
			return fmt.Sprintf("%d:%t", id, found)
		}
		after := before
		if r.Order == 0 {
			after = jsonopts.JoinUnknownOption(jsonopts.JoinUnknownOption(before, m), u)
		} else {
			after = jsonopts.JoinUnknownOption(jsonopts.JoinUnknownOption(before, u), m)
		}
		if !after.Flags.Get(jsonflags.Deterministic) {
			t.Fatalf("row %d: typed join lost unrelated option", i)
		}
		got := strings.Join([]string{
			fmt.Sprintf("m:%d", beforeM), fmt.Sprintf("u:%d", beforeU),
			fmt.Sprint(idM((*Marshalers)(castM))), fmt.Sprint(idU((*Unmarshalers)(castU))),
			read(before, WithMarshalers(nil)), read(before, WithUnmarshalers(nil)),
			read(after, WithMarshalers(nil)), read(after, WithUnmarshalers(nil)),
		}, "|")
		if got != r.Want {
			t.Fatalf("row %d: Go %q, Lean %q", i, got, r.Want)
		}
	}
}
