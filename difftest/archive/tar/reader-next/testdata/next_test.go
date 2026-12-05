package tar

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

var goLeanNextSourceError = errors.New("scripted tar next source")

type goLeanNextSource struct {
	data   []byte
	pos    int
	failAt int
}

func (s *goLeanNextSource) Read(b []byte) (int, error) {
	if s.pos == len(s.data) {
		return 0, io.EOF
	}
	end := min(len(s.data), s.pos+len(b))
	if s.failAt >= 0 {
		if s.pos >= s.failAt {
			return 0, goLeanNextSourceError
		}
		end = min(end, s.failAt)
	}
	size := copy(b, s.data[s.pos:end])
	s.pos += size
	return size, nil
}

func goLeanStatus(err error) string {
	switch err {
	case nil:
		return "ok"
	case io.EOF:
		return "eof"
	case io.ErrUnexpectedEOF:
		return "unexpected"
	case goLeanNextSourceError:
		return "source"
	default:
		panic(err)
	}
}

func TestGoLeanTarReaderNext(t *testing.T) {
	out, err := os.Create(os.Getenv("GOLEAN_TAR_READER_NEXT"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	writer := bufio.NewWriter(out)
	type entry struct {
		id, size int
		format   Format
		body     byte
	}
	add := func(files []entry, failAt int, ops []int) {
		var data bytes.Buffer
		tw := NewWriter(&data)
		for _, file := range files {
			h := &Header{Name: fmt.Sprintf("file%d", file.id), Typeflag: TypeReg,
				Size: int64(file.size), Mode: 0640, Uid: 17, Gid: 23, Format: file.format}
			if err := tw.WriteHeader(h); err != nil {
				t.Fatal(err)
			}
			if n, err := tw.Write(bytes.Repeat([]byte{file.body}, file.size)); err != nil || n != file.size {
				t.Fatalf("archive payload write = %d, %v", n, err)
			}
		}
		if err := tw.Close(); err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(writer, "%d %d", failAt, len(files))
		for _, file := range files {
			fmt.Fprintf(writer, " %d %d %d %d", file.id, file.size, file.format, file.body)
		}
		for _, op := range ops {
			fmt.Fprintf(writer, " %d", op)
		}
		run := func(public bool) string {
			source := &goLeanNextSource{data: data.Bytes(), failAt: failAt}
			reader := NewReader(source)
			advance := reader.next
			if public {
				advance = reader.Next
			}
			state := func() string {
				return fmt.Sprintf("%d:%d:%d:%s", source.pos, reader.curr.logicalRemaining(),
					reader.pad, goLeanStatus(reader.err))
			}
			var phases []string
			for _, op := range ops {
				if op < 0 {
					h, err := advance()
					entry := "-"
					if h != nil {
						entry = fmt.Sprintf("%s:%d:%d:%d:%d:%d:%d", h.Name, h.Size, h.Format,
							h.Typeflag, h.Mode, h.Uid, h.Gid)
					}
					phases = append(phases, fmt.Sprintf("%s:%s:%s", goLeanStatus(err), entry, state()))
					continue
				}
				buf := bytes.Repeat([]byte{255}, op)
				n, err := reader.Read(buf)
				var first byte
				if n != 0 {
					first = buf[0]
				}
				for i, b := range buf {
					if i < n && b != first || i >= n && b != 255 {
						t.Fatalf("inconsistent read buffer at byte %d", i)
					}
				}
				phases = append(phases, fmt.Sprintf("read:%d:%s:%d:%s", n, goLeanStatus(err), first, state()))
			}
			return strings.Join(phases, ",")
		}
		fmt.Fprintf(writer, "\t%s | %s\n", run(true), run(false))
	}
	for _, size := range []int{0, 1, 2, 511, 512, 513} {
		for _, f := range []Format{FormatUSTAR, FormatGNU} {
			for _, fail := range []int{-1, 0, 1, 511, 512, 513, 550, 1024, 1025, 2000, 2500} {
				for _, count := range []int{0, 1, 2} {
					files := []entry{{1, size, f, 37}, {2, 5, f, 42}}
					add(files[:count], fail, []int{-1, 0, 1, -1, 2, -1, -1})
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for i := range 16800 {
			files := make([]entry, random.IntN(4))
			for j := range files {
				f := FormatUSTAR
				if random.IntN(2) == 1 {
					f = FormatGNU
				}
				files[j] = entry{random.IntN(99999), random.IntN(705), f, byte(random.IntN(254) + 1)}
			}
			fail := -1
			if i%4 == 0 {
				fail = random.IntN(3400)
			}
			add(files, fail, []int{-1, random.IntN(725), -1, random.IntN(725), -1, -1, -1})
		}
	}
	if err := writer.Flush(); err != nil {
		t.Fatal(err)
	}
}
