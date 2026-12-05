package lzw

import (
	"bytes"
	"errors"
	"io"
	"slices"
	"testing"
)

var reviewFailure = errors.New("review delegate failure")

type reviewSource struct {
	*bytes.Reader
	attempts, closes int
}

func (r *reviewSource) ReadByte() (byte, error) {
	r.attempts++
	b, err := r.Reader.ReadByte()
	if err == io.EOF {
		return 0, reviewFailure
	}
	return b, err
}

func (r *reviewSource) Close() error {
	r.closes++
	return reviewFailure
}

type reviewSink struct {
	writes []byte
	fail   int
}

func (*reviewSink) Write(p []byte) (int, error) { return len(p), nil }
func (*reviewSink) Flush() error                { return nil }

func (w *reviewSink) WriteByte(b byte) error {
	w.writes = append(w.writes, b)
	if len(w.writes) == w.fail {
		return reviewFailure
	}
	return nil
}

func TestGoLeanLZWStateReview(t *testing.T) {
	t.Run("reader constructors, init, reset and close", func(t *testing.T) {
		src := &reviewSource{Reader: bytes.NewReader(nil)}
		a := NewReader(src, MSB, 8).(*Reader)
		b := newReader(src, MSB, 8)
		if a == b || a.r != src || b.r != src || b.width != 9 || b.clear != 256 ||
			b.eof != 257 || b.hi != 257 || b.overflow != 512 || b.last != decoderInvalidCode || src.attempts != 0 {
			t.Fatal("wrong fresh reader or code state")
		}
		a.bits, a.o, a.toRead = 0xaa, 1, []byte{7}
		a.init(nil, MSB, 1)
		if a.err == nil || a.err.Error() != "lzw: litWidth 1 out of range" || a.r != src || a.bits != 0xaa ||
			a.o != 1 || !slices.Equal(a.toRead, []byte{7}) {
			t.Fatal("invalid width changed unrelated reader state")
		}
		if err := a.Close(); err != nil || a.err != errClosed || src.closes != 0 || !slices.Equal(a.toRead, []byte{7}) {
			t.Fatal("Close changed pending bytes or closed the source")
		}
		a.Reset(nil, Order(5), 1)
		if a.err == nil || a.err.Error() != "lzw: unknown order" || a.read != nil || a.r != nil ||
			a.width != 0 || a.bits != 0 || a.o != 0 || a.toRead != nil {
			t.Fatal("invalid reset did not clear the state before selecting the error")
		}
	})
	t.Run("writer constructors, init and reset", func(t *testing.T) {
		dst := &reviewSink{}
		a := NewWriter(dst, LSB, 8).(*Writer)
		b := newWriter(dst, LSB, 8)
		if a == b || a.w != dst || b.w != dst || b.width != 9 || b.hi != 257 ||
			b.overflow != 512 || b.savedCode != invalidCode || len(dst.writes) != 0 {
			t.Fatal("wrong fresh writer or code state")
		}
		a.bits, a.table[12] = 0xaa, 11
		a.init(nil, MSB, 1)
		if a.err == nil || a.err.Error() != "lzw: litWidth 1 out of range" || a.w != dst ||
			a.order != LSB || a.bits != 0xaa || a.table[12] != 11 {
			t.Fatal("invalid width changed unrelated writer state")
		}
		a.Reset(nil, Order(5), 1)
		if a.err == nil || a.err.Error() != "lzw: unknown order" || a.write != nil || a.w != nil ||
			a.width != 0 || a.bits != 0 || a.table[12] != 0 || a.savedCode != 0 {
			t.Fatal("invalid reset did not clear state before selecting the error")
		}
	})
	t.Run("reader bit order and partial byte failure", func(t *testing.T) {
		for _, f := range []struct {
			read             func(*Reader) (uint16, error)
			code             uint16
			partial, residue uint32
		}{
			{(*Reader).readLSB, 0x1a5, 0xa5, 0x40},
			{(*Reader).readMSB, 0x14b, 0xa5000000, 0x02000000},
		} {
			for _, complete := range []bool{false, true} {
				data := []byte{0xa5}
				if complete {
					data = append(data, 0x81)
				}
				src := &reviewSource{Reader: bytes.NewReader(data)}
				r := Reader{r: src, width: 9}
				code, err := f.read(&r)
				if src.attempts != 2 {
					t.Fatalf("read made %d attempts, want 2", src.attempts)
				}
				if complete {
					if err != nil || code != f.code || r.bits != f.residue || r.nBits != 7 {
						t.Fatalf("complete read got %x %v, bits=%x nBits=%d", code, err, r.bits, r.nBits)
					}
				} else if err != reviewFailure || code != 0 || r.bits != f.partial || r.nBits != 8 {
					t.Fatalf("failed read got %x %v, bits=%x nBits=%d", code, err, r.bits, r.nBits)
				}
			}
		}
	})
	t.Run("writer fails on second whole byte", func(t *testing.T) {
		for _, f := range []struct {
			write           func(*Writer, uint32) error
			start, retained uint32
			want            [2]byte
		}{
			{(*Writer).writeLSB, 0x15, 0x157, [2]byte{0x95, 0x57}},
			{(*Writer).writeMSB, 0x15 << 27, 0x5e000000, [2]byte{0xad, 0x5e}},
		} {
			dst := &reviewSink{fail: 2}
			w := Writer{w: dst, bits: f.start, nBits: 5, width: 12}
			if err := f.write(&w, 0xabc); err != reviewFailure || w.bits != f.retained || w.nBits != 9 ||
				!slices.Equal(dst.writes, f.want[:]) {
				t.Fatalf("second byte failure got %v bits=%x nBits=%d bytes=%x", err, w.bits, w.nBits, dst.writes)
			}
		}
	})
}
