package jsontext

import (
	"encoding/json/internal/jsonwire"
	"io"
	"reflect"
	"strings"
	"testing"
)

func TestGoLeanDecoderSkip(t *testing.T) {
	const array = "[1,[2],3] true"
	cases := []struct {
		input                       string
		start, depth, length, steps int
		remainder                   bool
	}{
		{array, 0, 1, 1, 7, false},
		{array, 0, 1, 2, 8, false},
		{array, 0, 1, 3, 9, false},
		{array, 3, 2, 2, 2, false},
		{array, 2, 2, 1, 0, false},
		{array, 2, 2, 2, 3, false},
		{array, 2, 3, 0, 0, false},
		{array, 0, 0, 0, 0, true},
		{array, 1, 0, 0, 6, true},
		{array, 2, 0, 0, 0, true},
		{array, 3, 0, 0, 2, true},
		{"[1,]", 1, 0, 0, 2, true},
		{"[1", 1, 0, 0, 2, true},
		{`{"x":0}`, 1, 0, 0, 3, true},
		{`{"x":0}`, 1, 2, 1, 1, false},
		{"{", 1, 0, 0, 1, true},
		{"", 0, 1, 1, 1, false},
	}
	for i, c := range cases {
		newDecoder := func() *Decoder {
			d := NewDecoder(strings.NewReader(c.input))
			for range c.start {
				if _, err := d.ReadToken(); err != nil {
					t.Fatalf("case %d setup: %v", i, err)
				}
			}
			return d
		}
		d, reference := newDecoder(), newDecoder()
		var want error
		for range c.steps {
			if _, want = reference.ReadToken(); want != nil {
				break
			}
		}
		var got error
		if c.remainder {
			got = d.s.SkipValueRemainder()
		} else {
			got = d.s.SkipUntil(c.depth, int64(c.length))
		}
		if (got == io.EOF) != (want == io.EOF) || (got == nil) != (want == nil) ||
			got != nil && got.Error() != want.Error() || d.InputOffset() != reference.InputOffset() ||
			!reflect.DeepEqual(d.s.Tokens, reference.s.Tokens) {
			t.Fatalf("case %d input %q: error %v offset %d tokens %+v, want error %v offset %d tokens %+v", i, c.input, got, d.InputOffset(), d.s.Tokens, want, reference.InputOffset(), reference.s.Tokens)
		}
	}
	t.Logf("%d direct skip cases passed", len(cases))
	t.Run("helper", func(t *testing.T) {
		testSkipValue(t, func(d *Decoder) error { return d.s.SkipValue() })
	})
	t.Run("public", func(t *testing.T) {
		testSkipValue(t, (*Decoder).SkipValue)
	})
}

func testSkipValue(t *testing.T, skip func(*Decoder) error) {
	t.Helper()
	cases := []struct {
		input         string
		start, tokens int // zero tokens means one ReadValue
	}{
		{"", 0, 0}, {" true false", 0, 0}, {"null", 0, 0},
		{`"text"`, 0, 0}, {"-12.3e2", 0, 0}, {"]", 0, 0}, {"}", 0, 0},
		{"[0,[1],2] null", 0, 7}, {`{"x":[1]}`, 0, 6},
		{`{"x":[1]}`, 2, 3}, {"[1,", 0, 3}, {`{"x":}`, 0, 3},
		{"[0]", 2, 0}, {"[0,true]", 2, 0}, {"[]", 0, 2},
	}
	for _, c := range cases {
		d := NewDecoder(strings.NewReader(c.input))
		ref := NewDecoder(strings.NewReader(c.input))
		for _, decoder := range []*Decoder{d, ref} {
			for range c.start {
				if _, err := decoder.ReadToken(); err != nil {
					t.Fatalf("input %q setup: %v", c.input, err)
				}
			}
		}
		var want error
		if c.tokens == 0 {
			var flags jsonwire.ValueFlags
			_, want = ref.s.ReadValue(&flags)
		} else {
			for range c.tokens {
				if _, want = ref.ReadToken(); want != nil {
					break
				}
			}
		}
		got := skip(d)
		if (got == io.EOF) != (want == io.EOF) || (got == nil) != (want == nil) ||
			got != nil && got.Error() != want.Error() || d.InputOffset() != ref.InputOffset() ||
			!reflect.DeepEqual(d.s.Tokens, ref.s.Tokens) {
			t.Fatalf("input %q start %d: error %v offset %d, expected error %v offset %d", c.input, c.start, got, d.InputOffset(), want, ref.InputOffset())
		}
	}
	t.Logf("%d direct SkipValue cases passed", len(cases))
}
