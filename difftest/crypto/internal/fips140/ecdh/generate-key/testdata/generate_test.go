package ecdh

import (
	"bytes"
	"crypto/internal/fips140"
	"crypto/internal/rand"
	"errors"
	"testing"
)

type scriptedScalarReader struct {
	t            *testing.T
	rows         [][]byte
	width, calls int
	err          error
}

func (r *scriptedScalarReader) Read(dst []byte) (int, error) {
	r.calls++
	if len(dst) != r.width {
		r.t.Fatalf("read width %d, want %d", len(dst), r.width)
	}
	if len(r.rows) == 0 {
		return 0, r.err
	}
	n := copy(dst, r.rows[0])
	r.rows = r.rows[1:]
	return n, nil
}

func TestGoLeanGenerateKey(t *testing.T) {
	checkGenerateKey(t, P256(), 0)
	checkGenerateKey(t, P521(), 0xfe)
}

func checkGenerateKey[P Point[P]](t *testing.T, curve *Curve[P], high byte) {
	t.Helper()
	defer fips140.ResetServiceIndicator()
	width := len(curve.N)
	good := make([]byte, width)
	good[0] = high
	want := make([]byte, width)
	want[1] = 0x42
	expected, err := NewPrivateKey(curve, want)
	if err != nil {
		t.Fatal(err)
	}
	zero := make([]byte, width)
	zero[1] = 0x42
	rejected := bytes.Clone(curve.N)
	rejected[1] ^= 0x42
	injected := errors.New("reader error")
	for profile, rows := range [][][]byte{nil, {good}, {zero, good}, {rejected}} {
		fips140.ResetServiceIndicator()
		reader := &scriptedScalarReader{t: t, rows: rows, width: width, err: injected}
		selected := *curve
		calls := 0
		selected.newPoint = func() P {
			calls++
			return curve.newPoint()
		}
		key, err := GenerateKey(&selected, reader)
		if fips140.ServiceIndicator() {
			t.Fatal("custom reads must mark the operation non-approved")
		}
		if profile == 0 || profile == 3 {
			if key != nil || err != injected || reader.calls != len(rows)+1 || calls != 0 {
				t.Fatalf("profile %d: unexpected error, reads or point calls: %v, %d, %d", profile, err, reader.calls, calls)
			}
			continue
		}
		wantCalls := 1
		if fips140.Enabled {
			wantCalls++
		}
		if err != nil || key == nil || key.pub.curve != curve.curve || !bytes.Equal(key.d, want) ||
			!bytes.Equal(key.pub.q, expected.pub.q) || reader.calls != len(rows) || calls != wantCalls {
			t.Fatalf("profile %d: unexpected key, reads or point calls: %v, %d, %d", profile, err, reader.calls, calls)
		}
	}
	fips140.ResetServiceIndicator()
	key, err := GenerateKey(curve, rand.Reader)
	if err != nil || key == nil || !fips140.ServiceIndicator() {
		t.Fatalf("default reader: key %v, error %v, approval %t", key, err, fips140.ServiceIndicator())
	}
}
