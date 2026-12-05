package tar

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

var (
	helperSourceError = errors.New("scripted helper source error")
	helperSeekError   = errors.New("scripted helper seek error")
)

type helperReader struct {
	length, chunk, ending, pos int
	calls                      []int
	trace                      bool
}

func helperByte(pos int) byte { return byte(pos%251 + 1) }

func (r *helperReader) Read(b []byte) (int, error) {
	if r.trace {
		r.calls = append(r.calls, len(b))
	}
	n := min(max(r.length-r.pos, 0), len(b), r.chunk)
	for i := range n {
		b[i] = helperByte(r.pos + i)
	}
	r.pos += n
	if n == 0 || ((r.ending == 1 || r.ending == 2) && r.pos >= r.length) {
		if r.ending >= 2 {
			return n, helperSourceError
		}
		return n, io.EOF
	}
	return n, nil
}

type helperSeeker struct {
	*helperReader
	mode  int
	seeks []int64
}

func (r *helperSeeker) Seek(offset int64, whence int) (int64, error) {
	if whence != io.SeekCurrent || offset < 0 {
		panic("unexpected seek")
	}
	r.seeks = append(r.seeks, offset)
	if (len(r.seeks) == 1 && r.mode == 2) || (len(r.seeks) == 2 && r.mode == 3) {
		return 0, helperSeekError
	}
	r.pos += int(offset)
	return int64(r.pos), nil
}

func helperReply(err error) string {
	switch err {
	case nil:
		return "ok"
	case io.EOF:
		return "eof"
	case io.ErrUnexpectedEOF:
		return "unexpected-eof"
	case helperSourceError:
		return "source"
	case helperSeekError:
		return "seek"
	case ErrWriteTooLong:
		return "too-long"
	case ErrFieldTooLong:
		return "field"
	case errWriteHole:
		return "hole"
	default:
		return "unexpected:" + err.Error()
	}
}

func helperList[T ~int | ~int64 | ~byte](v []T) string {
	out := make([]string, len(v))
	for i, n := range v {
		out[i] = strconv.FormatInt(int64(n), 10)
	}
	return strings.Join(out, ".")
}

func TestGoLeanTarIOHelpers(t *testing.T) {
	file, e := os.Create(os.Getenv("GOLEAN_TAR_IO_HELPERS"))
	if e != nil {
		t.Fatal(e)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	add := func(length, chunk, ending, wanted, seek, flag, zeroLen, nonzero, specialLen int) {
		t.Helper()
		newReader := func() *helperReader { return &helperReader{length: length, chunk: chunk, ending: ending, trace: true} }
		dr := newReader()
		ds := &helperSeeker{helperReader: dr, mode: seek}
		var dsrc io.Reader = dr
		if seek != 0 {
			dsrc = ds
		}
		de := discard(dsrc, int64(wanted))
		eofReader := newReader()
		eoferr := ensureEOF(eofReader)
		runRead := func(read func(io.Reader, []byte) (int, error)) string {
			rr := newReader()
			buf := bytes.Repeat([]byte{0xfe}, wanted+3)
			n, e := read(rr, buf[:wanted])
			if rr.pos != n {
				t.Fatal("read count differs from source cursor")
			}
			for i, b := range buf {
				expect := byte(0xfe)
				if i < n {
					expect = helperByte(i)
				}
				if b != expect {
					t.Fatal("read did not preserve payload prefix or tail")
				}
			}
			return fmt.Sprintf("%d:%s:%s", n, helperReply(e), helperList(rr.calls))
		}
		sr := &helperReader{length: specialLen, chunk: chunk, ending: ending}
		if specialLen > 1000 {
			sr.chunk = 32768
		}
		sp, se := readSpecialFile(sr)
		if se == ErrFieldTooLong && sp != nil {
			t.Fatal("oversize special file returned bytes")
		}
		for i, b := range sp {
			if b != helperByte(i) {
				t.Fatal("special file bytes differ")
			}
		}
		z := bytes.Repeat([]byte{0xfe}, zeroLen+3)
		zn, ze := (zeroReader{}).Read(z[:zeroLen])
		if ze != nil || !bytes.Equal(z[zeroLen:], []byte{0xfe, 0xfe, 0xfe}) {
			t.Fatal("zeroReader corrupted its tail or errored")
		}
		w := make([]byte, zeroLen)
		if nonzero >= 0 && nonzero < len(w) {
			w[nonzero] = 17
		}
		before := bytes.Clone(w)
		wn, we := (zeroWriter{}).Write(w)
		if !bytes.Equal(w, before) {
			t.Fatal("zeroWriter modified its input")
		}
		fmt.Fprintf(out, "%d %d %d %d %d %d %d %d %d\t", length, chunk, ending, wanted, seek, flag, zeroLen, nonzero, specialLen)
		fmt.Fprintf(out, "%d:%s:%s:%s | %d:%s:%s | %t | %s | %s | %d:%d:%s | %d:%s | %d:%s\n",
			dr.pos, helperReply(de), helperList(ds.seeks), helperList(dr.calls),
			eofReader.pos, helperReply(eoferr), helperList(eofReader.calls), isHeaderOnlyType(byte(flag)),
			runRead(mustReadFull), runRead(tryReadFull), len(sp), sr.pos, helperReply(se), zn, helperList(z[:zeroLen]), wn, helperReply(we))
	}
	sizes := []int{0, 1, 2, 5, 16}
	for _, length := range sizes {
		for _, wanted := range sizes {
			for ending := range 4 {
				for seek := range 4 {
					add(length, 3, ending, wanted, seek, 47+length, wanted, length-1, length)
				}
			}
		}
	}
	for flag := range 256 {
		add(flag%17, flag%7+1, flag%4, flag%15, flag%4, flag, flag%21, flag%22-1, flag%80)
	}
	for _, length := range []int{maxSpecialFileSize - 1, maxSpecialFileSize, maxSpecialFileSize + 1, maxSpecialFileSize + 2} {
		for ending := range 4 {
			add(1, 1, ending, 1, 0, 48, 1, 0, length)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for range 16800 {
			add(random.IntN(128), 1+random.IntN(64), random.IntN(4), random.IntN(130), random.IntN(4),
				random.IntN(256), random.IntN(24), random.IntN(25)-1, random.IntN(128))
		}
	}
	if e := out.Flush(); e != nil {
		t.Fatal(e)
	}
}
