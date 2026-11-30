package jsontext

import (
	"bytes"
	"encoding/json/internal/jsonflags"
	"io"
	"testing"
)

type constructorWriter struct{ calls int }

func (w *constructorWriter) Write(b []byte) (int, error) { w.calls++; return len(b), nil }

func constructEncoder(w io.Writer, opts []Options) (e *Encoder, panicValue any) {
	defer func() { panicValue = recover() }()
	return NewEncoder(w, opts...), nil
}

func TestGoLeanNewEncoder(t *testing.T) {
	probe := new(constructorWriter)
	b := bytes.NewBuffer(append(make([]byte, 0, 32), "keep"...))
	var typedNil *bytes.Buffer
	writers := []io.Writer{nil, probe, b, typedNil}
	cases := 0
	for i, writer := range writers {
		for multi := range 2 {
			for colon := range 3 {
				for comma := range 3 {
					for indent := range 2 {
						cases++
						var opts []Options
						wantIndent := ""
						if indent == 1 {
							opts = append(opts, WithIndent("  "))
							wantIndent = "  "
						} else if multi == 1 {
							wantIndent = "\t"
						}
						opts = append(opts, Multiline(multi == 1))
						if colon != 0 {
							opts = append(opts, SpaceAfterColon(colon == 2))
						}
						if comma != 0 {
							opts = append(opts, SpaceAfterComma(comma == 2))
						}
						e, p := constructEncoder(writer, opts)
						if i == 0 {
							if p != "jsontext: invalid nil io.Writer" || e != nil {
								t.Fatalf("nil writer: %v %v", e, p)
							}
							continue
						}
						if p != nil || e == nil {
							t.Fatalf("writer %d panic %v", i, p)
						}
						if e.s.wr != writer || e.OutputOffset() != 0 || e.s.Tokens.Depth() != 1 || e.s.Tokens.Last.Length() != 0 || len(e.s.Buf) != 0 ||
							e.s.Flags.Get(jsonflags.Multiline) != (multi == 1) ||
							e.s.Flags.Get(jsonflags.SpaceAfterColon) != (colon == 2 || colon == 0 && multi == 1) ||
							e.s.Flags.Get(jsonflags.SpaceAfterComma) != (comma == 2) || e.s.Indent != wantIndent {
							t.Fatalf("writer %d multiline %d colon %d comma %d indent %d: incorrect initial state", i, multi, colon, comma, indent)
						}
						if i == 2 {
							if cap(e.s.Buf) != 28 || &e.s.Buf[:1][0] != &b.AvailableBuffer()[:1][0] {
								t.Fatal("encoder did not alias available bytes.Buffer storage")
							}
						} else if e.s.Buf != nil {
							t.Fatal("unexpected initial storage")
						}
					}
				}
			}
		}
	}
	if probe.calls != 0 || b.String() != "keep" {
		t.Fatal("construction wrote to the output")
	}
	t.Logf("%d encoder constructions passed", cases)
	testEncoderReset(t)
	testEncoderStateReset(t)
}

func encoderResetPanic(e *Encoder, w io.Writer, option Options) (p any) {
	defer func() { p = recover() }()
	e.Reset(w, option)
	return nil
}

func testEncoderReset(t *testing.T) {
	t.Helper()
	cases := 0
	for valid := range 2 {
		for alias := range 2 {
			for within := range 2 {
				for writer := range 4 {
					for multi := range 2 {
						cases++
						var old io.Writer = new(constructorWriter)
						if alias == 1 {
							old = bytes.NewBuffer(make([]byte, 0, 32))
						}
						e := NewEncoder(old, Multiline(true), SpaceAfterComma(true))
						if alias == 0 {
							e.s.Buf = make([]byte, 0, 32)
						}
						if err := e.WriteToken(BeginArray); err != nil {
							t.Fatal(err)
						}
						e.s.baseOffset = 9
						e.s.maxValue = 7
						e.s.availBuffer = make([]byte, 0, 8)
						scratch := e.s.availBuffer
						oldBuffer := e.s.Buf
						oldOffset := e.OutputOffset()
						e.s.Flags.Set(jsonflags.WithinArshalCall | jsonflags.Bools(within))
						if valid == 0 {
							e = nil
						}
						probe := new(constructorWriter)
						b := bytes.NewBuffer(append(make([]byte, 0, 32), "keep"...))
						var typedNil *bytes.Buffer
						outputs := []io.Writer{nil, probe, b, typedNil}
						got := encoderResetPanic(e, outputs[writer], Multiline(multi == 1))
						var want any
						switch {
						case valid == 0:
							want = "jsontext: invalid nil Encoder"
						case writer == 0:
							want = "jsontext: invalid nil io.Writer"
						case within == 1:
							want = "jsontext: cannot reset Encoder passed to json.MarshalerTo"
						}
						if got != want {
							t.Fatalf("reset panic %v, expected %v", got, want)
						}
						if e == nil {
							continue
						}
						if want != nil {
							if e.OutputOffset() != oldOffset || e.s.wr != old || &e.s.Buf[0] != &oldBuffer[0] {
								t.Fatal("reset panic changed the previous state")
							}
							continue
						}
						if e.OutputOffset() != 0 || e.s.Tokens.Depth() != 1 || len(e.s.Buf) != 0 || e.s.wr != outputs[writer] ||
							e.s.maxValue != 0 || &e.s.availBuffer[:1][0] != &scratch[:1][0] ||
							e.s.Flags.Get(jsonflags.Multiline) != (multi == 1) ||
							e.s.Flags.Get(jsonflags.SpaceAfterColon) != (multi == 1) ||
							e.s.Flags.Get(jsonflags.SpaceAfterComma) || probe.calls != 0 || b.String() != "keep" {
							t.Fatal("reset did not initialize the expected state")
						}
						switch {
						case writer == 2:
							if cap(e.s.Buf) != 28 || &e.s.Buf[:1][0] != &b.AvailableBuffer()[:1][0] {
								t.Fatal("new buffer was not aliased")
							}
						case alias == 1:
							if e.s.Buf != nil {
								t.Fatal("old writer buffer was retained")
							}
						default:
							if cap(e.s.Buf) != 32 || &e.s.Buf[:1][0] != &oldBuffer[0] {
								t.Fatal("private buffer was not reused")
							}
						}
					}
				}
			}
		}
	}
	t.Logf("%d encoder resets passed", cases)
}

func testEncoderStateReset(t *testing.T) {
	t.Helper()
	cases := 0
	for writer := range 4 {
		for _, capacity := range []int{0, 32} {
			for multi := range 2 {
				probe := new(constructorWriter)
				b := bytes.NewBuffer(append(make([]byte, 0, 32), "keep"...))
				var typedNil *bytes.Buffer
				w := []io.Writer{nil, probe, b, typedNil}[writer]
				e := NewEncoder(io.Discard, SpaceAfterComma(true))
				if err := e.WriteToken(BeginArray); err != nil {
					t.Fatal(err)
				}
				e.s.baseOffset, e.s.maxValue = 9, 7
				e.s.bufStats = bufferStatistics{strikes: 2, prevLen: 64}
				e.s.availBuffer = make([]byte, 0, 8)
				scratch := e.s.availBuffer
				e.s.Flags.Set(jsonflags.WithinArshalCall | 1)
				var supplied []byte
				if capacity != 0 {
					supplied = make([]byte, 0, capacity)
				}
				e.s.reset(supplied, w, Multiline(multi == 1))
				wantIndent := ""
				if multi == 1 {
					wantIndent = "\t"
				}
				if e.s.wr != w || e.OutputOffset() != 0 || e.s.Tokens.Depth() != 1 || e.s.Tokens.Last.Length() != 0 ||
					len(e.s.Buf) != 0 || e.s.maxValue != 0 || e.s.bufStats != (bufferStatistics{strikes: 2, prevLen: 64}) ||
					&e.s.availBuffer[:1][0] != &scratch[:1][0] || e.s.Flags.Get(jsonflags.WithinArshalCall) || e.s.Indent != wantIndent ||
					e.s.Flags.Get(jsonflags.SpaceAfterComma) || e.s.Flags.Get(jsonflags.SpaceAfterColon) != (multi == 1) ||
					e.s.Flags.Get(jsonflags.Multiline) != (multi == 1) || probe.calls != 0 || b.String() != "keep" {
					t.Fatalf("writer %d capacity %d multiline %d: incorrect reset state", writer, capacity, multi)
				}
				want := supplied
				if writer == 2 {
					want = b.AvailableBuffer()
				}
				if cap(e.s.Buf) != cap(want) || cap(want) != 0 && &e.s.Buf[:1][0] != &want[:1][0] {
					t.Fatalf("writer %d capacity %d: incorrect backing storage", writer, capacity)
				}
				cases++
			}
		}
	}
	t.Logf("%d internal encoder resets passed", cases)
}
