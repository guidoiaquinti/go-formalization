package sha3

import (
	"bytes"
	"reflect"
	"testing"
)

func TestGoLeanShakeMetadata(t *testing.T) {
	cases := []struct {
		name       string
		newState   func() *SHAKE
		size, rate int
	}{
		{"zero", func() *SHAKE { return new(SHAKE) }, 64, (1600 - 512) / 8},
		{"SHAKE128", NewSHAKE128, 32, (1600 - 256) / 8},
		{"SHAKE256", NewSHAKE256, 64, (1600 - 512) / 8},
		{"cSHAKE128", func() *SHAKE { return NewCSHAKE128([]byte("N"), []byte("S")) }, 32, (1600 - 256) / 8},
		{"cSHAKE256", func() *SHAKE { return NewCSHAKE256([]byte("N"), []byte("S")) }, 64, (1600 - 512) / 8},
	}
	snapshot := func(t *testing.T, s *SHAKE) []byte {
		t.Helper()
		b, err := s.s.MarshalBinary()
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for _, query := range []bool{false, true} {
				fresh := c.newState()
				states := []*SHAKE{fresh}
				expected := NewSHAKE256()
				if c.name != "zero" {
					expected = fresh
					absorbing := c.newState()
					if _, err := absorbing.Write([]byte("payload")); err != nil {
						t.Fatal(err)
					}
					squeezing := *absorbing
					if _, err := squeezing.Read(make([]byte, 19)); err != nil {
						t.Fatal(err)
					}
					states = append(states, absorbing, &squeezing)
				}
				for _, s := range states {
					initialSize, initialRate := c.size, c.rate
					if c.name == "zero" {
						initialSize, initialRate = 0, 0
					}
					var initialState []byte
					if initialSize != 0 {
						initialState = snapshot(t, s)
					}
					if size, rate := s.s.Size(), s.s.BlockSize(); size != initialSize || rate != initialRate {
						t.Fatalf("internal size and rate %d %d, expected %d %d", size, rate, initialSize, initialRate)
					}
					if initialSize == 0 {
						if !reflect.DeepEqual(s, new(SHAKE)) {
							t.Fatal("internal access initialized the zero value")
						}
					} else if !bytes.Equal(snapshot(t, s), initialState) {
						t.Fatal("internal metadata access changed the sponge state")
					}
					want := expected
					if s.s.Size() != 0 {
						want = s
					}
					before := snapshot(t, want)
					if query {
						if rate := s.BlockSize(); rate != c.rate {
							t.Fatalf("rate %d, expected %d", rate, c.rate)
						}
					} else {
						s.init()
					}
					if s.s.Size() != c.size || s.s.BlockSize() != c.rate || !bytes.Equal(snapshot(t, s), before) {
						t.Fatalf("unexpected metadata or sponge state after query=%v", query)
					}
				}
			}
		})
	}
}
