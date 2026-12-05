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
	sparseWriteSinkError = errors.New("scripted sparse sink error")
	sparseWriteSeekError = errors.New("scripted sparse source seek error")
)

type sparseWriteSink struct {
	data   []byte
	budget int
}

func (s *sparseWriteSink) Write(data []byte) (int, error) {
	n := min(len(data), s.budget-len(s.data))
	s.data = append(s.data, data[:n]...)
	if n != len(data) {
		return n, sparseWriteSinkError
	}
	return n, nil
}

type sparseWriteSource struct {
	reader *bytes.Reader
	cursor int
}

func (s *sparseWriteSource) Read(b []byte) (int, error) {
	n, err := s.reader.Read(b)
	s.cursor += n
	return n, err
}

type sparseWriteSeeker struct {
	*sparseWriteSource
	mode  int
	seeks []int64
}

func (s *sparseWriteSeeker) Seek(offset int64, whence int) (int64, error) {
	if whence != io.SeekCurrent || offset < 0 {
		panic("unexpected sparse source seek")
	}
	s.seeks = append(s.seeks, offset)
	if (len(s.seeks) == 1 && s.mode == 2) || (len(s.seeks) == 2 && s.mode == 3) {
		return 0, sparseWriteSeekError
	}
	pos, err := s.reader.Seek(offset, whence)
	if err == nil {
		s.cursor = int(pos)
	}
	return pos, err
}

func sparseWriteReply(err error) string {
	switch err {
	case nil:
		return "ok"
	case errWriteHole:
		return "hole"
	case ErrWriteTooLong:
		return "too-long"
	case sparseWriteSinkError:
		return "sink"
	case sparseWriteSeekError:
		return "seek"
	default:
		return "unexpected:" + err.Error()
	}
}

func sparseWriteList[T ~byte | ~int64](values []T) string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = strconv.FormatInt(int64(v), 10)
	}
	return strings.Join(out, ".")
}

func TestGoLeanTarSparseWriter(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TAR_SPARSE_WRITER"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	add := func(a, b, c, d, start, request, mode, budget, nonzero int) {
		t.Helper()
		full := make([]byte, a+b+c+d)
		for p := range full {
			if p < a {
				full[p] = 'A'
			} else if p >= a+b && p < a+b+c {
				full[p] = 'B'
			}
		}
		var dense []byte
		logical := append([]byte(nil), full[start:]...)
		for i, x := range logical {
			if x != 0 {
				dense = append(dense, x)
			} else if nonzero == 1 {
				logical[i] = 'X'
			}
		}
		newWriter := func() (*sparseFileWriter, *sparseWriteSink) {
			var extents sparseDatas
			if start < a {
				extents = append(extents, sparseEntry{Offset: 0, Length: int64(a)})
			}
			if start < a+b+c || d == 0 {
				extents = append(extents, sparseEntry{Offset: int64(a + b), Length: int64(c)})
			}
			if d != 0 {
				extents = append(extents, sparseEntry{Offset: int64(a + b + c + d)})
			}
			sink := &sparseWriteSink{budget: budget}
			return &sparseFileWriter{fw: &regFileWriter{w: sink, nb: int64(len(dense))}, sp: extents, pos: int64(start)}, sink
		}
		w, ws := newWriter()
		l, p := w.logicalRemaining(), w.physicalRemaining()
		data := append([]byte(nil), logical...)
		if request > len(data) {
			data = append(data, bytes.Repeat([]byte{'Z'}, request-len(data))...)
		}
		n, ew := w.Write(data[:request])
		if !bytes.Equal(ws.data, dense[:len(ws.data)]) {
			t.Fatal("sparse Write yielded incorrect dense prefix")
		}
		r, rs := newWriter()
		source := &sparseWriteSource{reader: bytes.NewReader(logical)}
		seeker := &sparseWriteSeeker{sparseWriteSource: source, mode: mode}
		var input io.Reader = source
		if mode != 0 {
			input = seeker
		}
		nr, er := r.ReadFrom(input)
		if !bytes.Equal(rs.data, dense[:len(rs.data)]) {
			t.Fatal("sparse ReadFrom yielded incorrect dense prefix")
		}
		fmt.Fprintf(out, "%d %d %d %d %d %d %d %d %d\t", a, b, c, d, start, request, mode, budget, nonzero)
		fmt.Fprintf(out, "%d:%d | %d:%s:%d:%d:%s | %d:%s:%d:%d:%d:%s[%s]\n", l, p, n, sparseWriteReply(ew),
			w.logicalRemaining(), w.physicalRemaining(), sparseWriteList(ws.data), nr, sparseWriteReply(er),
			r.logicalRemaining(), r.physicalRemaining(), source.cursor, sparseWriteList(rs.data), sparseWriteList(seeker.seeks))
	}
	for a := range 3 {
		for b := 1; b <= 2; b++ {
			for c := 1; c <= 2; c++ {
				for d := range 3 {
					for _, start := range []int{0, a, a + b, a + b + c + d} {
						for mode := range 4 {
							for nonzero := range 2 {
								add(a, b, c, d, start, (a+b+c+d)%4, mode, (start+mode)%5, nonzero)
							}
						}
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for range 16800 {
			a, b, c, d := random.IntN(24), 1+random.IntN(24), 1+random.IntN(24), random.IntN(24)
			total := a + b + c + d
			add(a, b, c, d, random.IntN(total+1), random.IntN(total+2), random.IntN(4), random.IntN(a+c+2), random.IntN(2))
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
