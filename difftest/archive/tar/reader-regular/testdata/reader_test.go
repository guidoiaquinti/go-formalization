package tar

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

var goLeanReaderError = errors.New("scripted tar source")

type goLeanReaderSource struct {
	calls   int
	stopAt  int
	count   int
	failure error
	seed    int
	event   string
	value   byte
}

func (s *goLeanReaderSource) Read(p []byte) (int, error) {
	s.calls++
	size := len(p)
	var err error
	if s.calls == s.stopAt {
		size = min(size, s.count)
		err = s.failure
	}
	s.value = byte((s.calls+s.seed)%251 + 1)
	for i := range p[:size] {
		p[i] = s.value
	}
	s.event = fmt.Sprintf("%d:%d:%d", len(p), size, s.value)
	return size, err
}

func goLeanStatus(err error) string {
	switch err {
	case nil:
		return "ok"
	case io.EOF:
		return "eof"
	case io.ErrUnexpectedEOF:
		return "unexpected"
	case ErrHeader:
		return "header"
	case goLeanReaderError:
		return "source"
	default:
		panic(err)
	}
}

func TestGoLeanTarReaderRegular(t *testing.T) {
	out, err := os.Create(os.Getenv("GOLEAN_TAR_READER_REGULAR"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	writer := bufio.NewWriter(out)
	add := func(prior, sticky, size int, flag byte, stopCall, count, failure, seed int, reads []int) {
		source := &goLeanReaderSource{stopAt: stopCall, count: count, failure: goLeanReaderError, seed: seed}
		if failure == 1 {
			source.failure = io.EOF
		}
		reader := NewReader(source)
		if current, ok := reader.curr.(*regFileReader); reader.r != source || !ok || current.r != source ||
			reader.blk != (block{}) {
			t.Fatal("NewReader returned unexpected initial state")
		}
		state := func() string {
			return fmt.Sprintf("%d:%d:%s:%d", reader.curr.logicalRemaining(), reader.pad, goLeanStatus(reader.err), source.calls)
		}
		trace := []string{state()}
		if err := reader.handleRegularFile(&Header{Typeflag: TypeReg, Size: int64(prior)}); err != nil {
			t.Fatal(err)
		}
		switch sticky {
		case 1:
			reader.err = io.EOF
		case 2:
			reader.err = goLeanReaderError
		}
		old := reader.curr
		status := goLeanStatus(reader.handleRegularFile(&Header{Typeflag: flag, Size: int64(size)}))
		if current, ok := reader.curr.(*regFileReader); !ok || current.r != source {
			t.Fatal("regular setup changed the underlying source")
		}
		trace = append(trace, fmt.Sprintf("%s:%t:%s", status, reader.curr != old, state()))
		fmt.Fprintf(writer, "%d %d %d %d %d %d %d %d", prior, sticky, size, flag, stopCall, count, failure, seed)
		for _, requested := range reads {
			var backing [725]byte
			const marker = 0xff
			for i := range backing {
				backing[i] = marker
			}
			source.event = "-"
			n, err := reader.Read(backing[:requested])
			for i, x := range backing {
				want := byte(marker)
				if i < n {
					want = source.value
				}
				if x != want {
					t.Fatalf("read returned wrong byte at index %d: got %d want %d", i, x, want)
				}
			}
			trace = append(trace, fmt.Sprintf("%d:%s:%s[%s]", n, goLeanStatus(err), state(), source.event))
			fmt.Fprintf(writer, " %d", requested)
		}
		fmt.Fprintf(writer, "\t%s\n", strings.Join(trace, " | "))
	}
	flags := [...]byte{TypeReg, TypeRegA, TypeLink, TypeSymlink, TypeChar, TypeBlock, TypeDir, TypeFifo}
	for _, size := range []int{-1, 0, 1, 2, 511, 512, 513} {
		for _, flag := range flags {
			for sticky := range 3 {
				for fail := range 3 {
					for _, count := range []int{0, 2, 512} {
						add(3, sticky, size, flag, fail, count, fail%2, 17,
							[]int{0, 2, 511, 725, 0, 1})
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for i := range 16800 {
			size := random.IntN(704) - 1
			requests := make([]int, 6)
			for j := range requests {
				requests[j] = random.IntN(726)
			}
			if i%2 == 0 {
				requests[0] = 0
			}
			sticky := 0
			if i%8 == 0 {
				sticky = i % 3
			}
			add(random.IntN(20), sticky, size, flags[random.IntN(len(flags))], random.IntN(8),
				random.IntN(725), random.IntN(2), random.IntN(256), requests)
		}
	}
	if err := writer.Flush(); err != nil {
		t.Fatal(err)
	}
}
