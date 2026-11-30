package jsontext

import (
	"bytes"
	"encoding/json/internal/jsonflags"
	"io"
	"strings"
	"testing"
)

type initReader struct{ calls int }

func (r *initReader) Read([]byte) (int, error) { r.calls++; return 0, io.EOF }

func constructDecoder(rd io.Reader, opts []Options) (d *Decoder, panicValue any) {
	defer func() { panicValue = recover() }()
	return NewDecoder(rd, opts...), nil
}

func TestGoLeanNewDecoder(t *testing.T) {
	probe := new(initReader)
	buffer := bytes.NewBufferString("true")
	var typedNil *bytes.Buffer
	readers := []io.Reader{nil, probe, buffer, typedNil}
	variants := []Options{AllowDuplicateNames(false), AllowDuplicateNames(true), AllowInvalidUTF8(false), AllowInvalidUTF8(true)}
	cases := 0
	for i, rd := range readers {
		var visit func([]Options, bool, bool)
		visit = func(opts []Options, dup, utf8 bool) {
			cases++
			d, p := constructDecoder(rd, opts)
			if i == 0 {
				if p != "jsontext: invalid nil io.Reader" || d != nil {
					t.Fatalf("nil reader returned %v, panic %v", d, p)
				}
			} else {
				if p != nil || d == nil {
					t.Fatalf("reader %d: panic %v", i, p)
				}
				if d.s.rd != rd || d.s.buf != nil || d.InputOffset() != 0 || d.s.Tokens.Depth() != 1 || d.s.Tokens.Last.Length() != 0 ||
					d.s.peekPos != 0 || d.s.peekErr != nil || d.s.Flags.Get(jsonflags.AllowDuplicateNames) != dup || d.s.Flags.Get(jsonflags.AllowInvalidUTF8) != utf8 {
					t.Fatalf("reader %d: incorrect initial decoder state", i)
				}
			}
			if len(opts) < 3 {
				for j, opt := range variants {
					if j < 2 {
						visit(append(opts, opt), j == 1, utf8)
					} else {
						visit(append(opts, opt), dup, j == 3)
					}
				}
			}
		}
		visit(nil, false, false)
	}
	if probe.calls != 0 || buffer.String() != "true" {
		t.Fatal("constructor read from its input")
	}
	// Independent new decoders do not share mutable state.
	a, b := NewDecoder(strings.NewReader("true")), NewDecoder(strings.NewReader("false"))
	if _, err := a.ReadToken(); err != nil || b.InputOffset() != 0 {
		t.Fatalf("independent decoder state: %v", err)
	}
	t.Logf("%d constructor cases passed", cases)
	testDecoderReset(t)
	testDecoderStateReset(t)
}

func resetDecoderForTest(d *Decoder, rd io.Reader, opts []Options) (p any) {
	defer func() { p = recover() }()
	d.Reset(rd, opts...)
	return nil
}

func testDecoderReset(t *testing.T) {
	t.Helper()
	variants := []Options{AllowDuplicateNames(false), AllowDuplicateNames(true), AllowInvalidUTF8(false), AllowInvalidUTF8(true)}
	cases := 0
	for valid := range 2 {
		for alias := range 2 {
			for within := range 2 {
				for reader := range 2 {
					for _, changes := range [][]int{nil, {1}, {3}, {1, 0, 3}, {3, 1, 2}} {
						cases++
						var old io.Reader = strings.NewReader("[1,2]")
						if alias == 1 {
							old = bytes.NewBuffer(append(make([]byte, 0, 32), "[1,2]"...))
						}
						d := NewDecoder(old, AllowDuplicateNames(true), AllowInvalidUTF8(true))
						if _, err := d.ReadToken(); err != nil {
							t.Fatal(err)
						}
						if alias == 0 {
							d.s.buf = append(make([]byte, 0, 32), d.s.buf...)
						}
						oldBytes := d.s.buf
						oldOffset := d.InputOffset()
						d.s.Flags.Set(jsonflags.WithinArshalCall | jsonflags.Bools(within))
						if valid == 0 {
							d = nil
						}
						var rd io.Reader
						probe := new(initReader)
						if reader == 1 {
							rd = probe
						}
						var opts []Options
						dup, utf8 := false, false
						for _, c := range changes {
							opts = append(opts, variants[c])
							if c < 2 {
								dup = c == 1
							} else {
								utf8 = c == 3
							}
						}
						got := resetDecoderForTest(d, rd, opts)
						var want any
						switch {
						case valid == 0:
							want = "jsontext: invalid nil Decoder"
						case reader == 0:
							want = "jsontext: invalid nil io.Reader"
						case within == 1:
							want = "jsontext: cannot reset Decoder passed to json.UnmarshalerFrom"
						}
						if got != want {
							t.Fatalf("reset panic %v, expected %v", got, want)
						}
						if d == nil {
							continue
						}
						if want != nil {
							if d.InputOffset() != oldOffset || d.s.rd != old || &d.s.buf[0] != &oldBytes[0] {
								t.Fatal("reset panic changed the previous state")
							}
							continue
						}
						if d.s.rd != rd || probe.calls != 0 || len(d.s.buf) != 0 || d.InputOffset() != 0 ||
							d.s.Tokens.Depth() != 1 || d.s.Tokens.Last.Length() != 0 || d.s.peekPos != 0 || d.s.peekErr != nil ||
							d.s.Flags.Get(jsonflags.AllowDuplicateNames) != dup || d.s.Flags.Get(jsonflags.AllowInvalidUTF8) != utf8 {
							t.Fatal("reset did not establish fresh state")
						}
						if alias == 1 {
							if d.s.buf != nil {
								t.Fatal("bytes.Buffer storage was retained")
							}
						} else if cap(d.s.buf) != 32 || &d.s.buf[:1][0] != &oldBytes[0] {
							t.Fatal("private buffer storage was not reused")
						}
					}
				}
			}
		}
	}
	t.Logf("%d reset cases passed", cases)
}

func testDecoderStateReset(t *testing.T) {
	t.Helper()
	probe := new(initReader)
	b := bytes.NewBufferString("null")
	var typedNil *bytes.Buffer
	readers := []io.Reader{nil, probe, b, typedNil}
	cases := 0
	for mode, rd := range readers {
		for buffered := range 2 {
			for options := range 3 {
				d := NewDecoder(strings.NewReader("[1,2]"), AllowDuplicateNames(true), AllowInvalidUTF8(true))
				if _, err := d.ReadToken(); err != nil {
					t.Fatal(err)
				}
				d.PeekKind()
				cache := new([256]string)
				cache[0] = "sentinel"
				d.s.StringCache = cache
				var supplied []byte
				if buffered != 0 {
					supplied = append(make([]byte, 0, 32), "true"...)
				}
				var opts []Options
				switch options {
				case 1:
					opts = []Options{AllowDuplicateNames(true), AllowInvalidUTF8(false)}
				case 2:
					opts = []Options{d.Options()} // the option source aliases the old state
				}
				d.s.reset(supplied, rd, opts...)
				if d.s.rd != rd || d.InputOffset() != 0 || d.s.Tokens.Depth() != 1 || d.s.Tokens.Last.Length() != 0 ||
					d.s.prevStart != 0 || d.s.prevEnd != 0 || d.s.peekPos != 0 || d.s.peekErr != nil ||
					d.s.StringCache != cache || cache[0] != "sentinel" ||
					d.s.Flags.Get(jsonflags.AllowDuplicateNames) != (options != 0) ||
					d.s.Flags.Get(jsonflags.AllowInvalidUTF8) != (options == 2) ||
					!bytes.Equal(d.s.buf, supplied) || cap(d.s.buf) != cap(supplied) ||
					buffered != 0 && &d.s.buf[0] != &supplied[0] {
					t.Fatalf("reader %d buffer %d options %d: incorrect internal reset state", mode, buffered, options)
				}
				cases++
			}
		}
	}
	if probe.calls != 0 || b.String() != "null" {
		t.Fatal("reset consumed reader data")
	}
	t.Logf("%d internal decoder resets passed", cases)
}
