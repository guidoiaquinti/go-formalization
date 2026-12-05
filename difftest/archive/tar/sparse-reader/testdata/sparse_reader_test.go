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
	sparseReadSinkError = errors.New("scripted sparse output error")
	sparseReadSeekError = errors.New("scripted sparse seek error")
)

type sparseReadSink struct {
	cursor, budget int
	bytes          []byte
	events         []string
}

func (s *sparseReadSink) Write(data []byte) (int, error) {
	accepted := min(len(data), max(s.budget-s.cursor, 0))
	if accepted > 0 {
		if end := s.cursor + accepted; end > len(s.bytes) {
			s.bytes = append(s.bytes, make([]byte, end-len(s.bytes))...)
		}
		copy(s.bytes[s.cursor:], data[:accepted])
		s.cursor += accepted
	}
	s.events = append(s.events, fmt.Sprintf("w%d:%d", len(data), accepted))
	if accepted != len(data) {
		return accepted, sparseReadSinkError
	}
	return accepted, nil
}

type sparseReadSeeker struct {
	*sparseReadSink
	mode  int
	calls int
}

func (s *sparseReadSeeker) Seek(offset int64, whence int) (int64, error) {
	if whence != io.SeekCurrent || offset < 0 {
		panic("unexpected sparse seek")
	}
	s.calls++
	s.events = append(s.events, fmt.Sprintf("s%d", offset))
	if (s.calls == 1 && s.mode == 2) || (s.calls == 2 && s.mode == 3) {
		return 0, sparseReadSeekError
	}
	s.cursor += int(offset)
	return int64(s.cursor), nil
}

func sparseReadReply(err error) string {
	switch err {
	case nil:
		return "ok"
	case io.EOF:
		return "eof"
	case sparseReadSinkError:
		return "sink"
	case sparseReadSeekError:
		return "seek"
	default:
		return "unexpected:" + err.Error()
	}
}

func sparseReadBytes(data []byte) string {
	parts := make([]string, len(data))
	for i, b := range data {
		parts[i] = strconv.Itoa(int(b))
	}
	return strings.Join(parts, ".")
}

func TestGoLeanTarSparseReader(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TAR_SPARSE_READER"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	add := func(a, b, c, d, start, request, mode, budget int) {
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
		for _, x := range full[start:] {
			if x != 0 {
				dense = append(dense, x)
			}
		}
		newReader := func() *sparseFileReader {
			holes := sparseHoles{{Offset: int64(a), Length: int64(b)}, {Offset: int64(a + b + c), Length: int64(d)}}
			if start >= a+b {
				holes = holes[1:]
			}
			return &sparseFileReader{fr: &regFileReader{r: bytes.NewReader(dense), nb: int64(len(dense))}, sp: holes, pos: int64(start)}
		}
		r := newReader()
		logical, physical := r.logicalRemaining(), r.physicalRemaining()
		buf := bytes.Repeat([]byte{0xff}, request)
		n, rerr := r.Read(buf)
		if !bytes.Equal(buf[:n], full[start:start+n]) || !bytes.Equal(buf[n:], bytes.Repeat([]byte{0xff}, request-n)) {
			t.Fatal("sparse Read did not preserve the logical prefix and buffer tail")
		}
		wr := newReader()
		sink := &sparseReadSink{budget: budget}
		var target io.Writer = sink
		if mode != 0 {
			target = &sparseReadSeeker{sparseReadSink: sink, mode: mode}
		}
		w, werr := wr.WriteTo(target)
		if !bytes.Equal(sink.bytes, full[start:start+len(sink.bytes)]) {
			t.Fatal("sparse WriteTo did not preserve the logical prefix")
		}
		fmt.Fprintf(out, "%d %d %d %d %d %d %d %d\t", a, b, c, d, start, request, mode, budget)
		fmt.Fprintf(out, "%d:%d | %d:%s:%d:%d:%s | %d:%s:%d:%d:%d:%s[%s]\n", logical, physical, n,
			sparseReadReply(rerr), r.logicalRemaining(), r.physicalRemaining(), sparseReadBytes(buf[:n]),
			w, sparseReadReply(werr), wr.logicalRemaining(), wr.physicalRemaining(), sink.cursor,
			sparseReadBytes(sink.bytes), strings.Join(sink.events, ","))
	}
	for a := range 3 {
		for b := 1; b <= 2; b++ {
			for c := 1; c <= 2; c++ {
				for d := range 3 {
					for _, start := range []int{0, a, a + b, a + b + c + d} {
						for mode := range 4 {
							add(a, b, c, d, start, (a+b+c+d)%4, mode, (start+mode)%5)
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
			add(a, b, c, d, random.IntN(total+1), random.IntN(total+2), random.IntN(4), random.IntN(total+2))
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
