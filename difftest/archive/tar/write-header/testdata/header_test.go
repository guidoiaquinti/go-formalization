package tar

import (
	"bufio"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

var goLeanHeaderSinkError = errors.New("scripted header sink")

type goLeanHeaderSink struct {
	events  []string
	failAt  int
	partial int
}

func (s *goLeanHeaderSink) Write(data []byte) (int, error) {
	out := len(data)
	var err error
	if len(s.events)+1 == s.failAt {
		out = min(out, s.partial)
		err = goLeanHeaderSinkError
	}
	var positions []string
	for i, b := range data {
		if b != 0 {
			positions = append(positions, fmt.Sprintf("%d:%d", i, b))
		}
	}
	s.events = append(s.events, fmt.Sprintf("%d:%d[%s]", len(data), out, strings.Join(positions, ",")))
	return out, err
}

func goLeanStatus(err error) string {
	switch err {
	case nil:
		return "ok"
	case goLeanHeaderSinkError:
		return "sink"
	}
	switch text := err.Error(); {
	case strings.Contains(text, "filename may not have trailing slash"):
		return "slash"
	case strings.Contains(text, "negative size"):
		return "size"
	case strings.Contains(text, "missed writing"):
		return "missed"
	default:
		if _, ok := err.(headerError); !ok {
			panic(err)
		}
		return "format"
	}
}

func goLeanBit(value bool) int {
	if value {
		return 1
	}
	return 0
}

func TestGoLeanTarWriteHeader(t *testing.T) {
	out, err := os.Create(os.Getenv("GOLEAN_TAR_WRITE_HEADER"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	writer := bufio.NewWriter(out)
	add := func(id int, slash bool, flag byte, requested Format, size, mode, uid, mtime int, half, access, writable bool,
		remaining, padding, failAt, partial int) {
		name := fmt.Sprintf("file%d", id)
		if slash {
			name += "/"
		}
		nanos := int64(0)
		if half {
			nanos = 500000000
		}
		header := &Header{Name: name, Typeflag: flag, Format: requested, Size: int64(size), Mode: int64(mode),
			Uid: uid, ModTime: time.Unix(int64(mtime), nanos)}
		if access {
			header.AccessTime = time.Unix(2, 0)
		}
		if flag == TypeLink || flag == TypeSymlink {
			header.Linkname = "link"
		}
		allowed, pax, err := header.allowedFormats()
		var pairs []string
		for _, k := range []string{"atime", "mtime", "size", "uid"} {
			if v, ok := pax[k]; ok {
				pairs = append(pairs, k+"="+v)
			}
		}
		if len(pairs) != len(pax) {
			t.Fatalf("unexpected PAX records %v", pax)
		}
		result := "-"
		if writable {
			sink := &goLeanHeaderSink{failAt: failAt, partial: partial}
			tw := NewWriter(sink)
			tw.pad = int64(padding)
			tw.curr = &regFileWriter{sink, int64(remaining)}
			tw.hdr = Header{Name: "previous"}
			before := *header
			writeErr := tw.WriteHeader(header)
			if before.Name != header.Name || before.Typeflag != header.Typeflag || before.Size != header.Size ||
				before.ModTime != header.ModTime || before.AccessTime != header.AccessTime {
				t.Fatal("WriteHeader changed its input Header")
			}
			current := "-"
			if tw.hdr.Name != "previous" {
				h := &tw.hdr
				current = fmt.Sprintf("%s:%d:%d:%d:%d:%d:%d:%t:%t", h.Name, h.Typeflag, h.Format,
					h.Size, h.Mode, h.Uid, h.ModTime.Unix(), h.ModTime.Nanosecond() != 0, !h.AccessTime.IsZero())
			}
			result = fmt.Sprintf("%d:%d:%s:%s:%s:%s", tw.curr.logicalRemaining(), tw.pad,
				goLeanStatus(tw.err), goLeanStatus(writeErr), current, strings.Join(sink.events, ";"))
		}
		fmt.Fprintf(writer, "%d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d\t%d:%s:%s | %s\n",
			strconv.IntSize, id, goLeanBit(slash), flag, requested, size, mode, uid, mtime, goLeanBit(half),
			goLeanBit(access), goLeanBit(writable), remaining, padding, failAt, partial, allowed,
			goLeanStatus(err), strings.Join(pairs, ","), result)
	}
	flags := [...]byte{TypeRegA, TypeReg, TypeLink, TypeSymlink, TypeChar, TypeBlock, TypeDir, TypeFifo}
	formats := [...]Format{0, FormatUSTAR, FormatPAX, FormatGNU, FormatUSTAR | FormatPAX | FormatGNU}
	for _, flag := range flags {
		for _, f := range formats {
			for _, size := range []int{0, 1, 511, 512} {
				for fail := range 4 {
					add(1, flag == TypeDir, flag, f, size, 0640, 7, 1, f == 0, f == FormatGNU, true,
						0, 31, fail, 129)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for i := range 16800 {
			flag, requested := flags[random.IntN(len(flags))], formats[random.IntN(len(formats))]
			name, slash := random.IntN(1<<24), i%7 == 0
			size, mode, uid, mtime := random.IntN(1025), random.IntN(4096), random.IntN(100), random.IntN(4096)
			if i%13 == 0 && !isHeaderOnlyType(flag) && (flag != TypeRegA || !slash) {
				size = -1
			}
			if i%5 == 0 {
				mode = -1
			}
			if requested == FormatGNU && i%4 == 0 {
				uid = -1
			}
			remaining := 0
			if i%9 == 0 {
				remaining = 3
			}
			add(name, slash, flag, requested, size, mode, uid, mtime,
				(requested == 0 || requested == FormatGNU) && i%3 == 0,
				requested == FormatGNU && i%3 == 0, true,
				remaining, random.IntN(512), random.IntN(5), random.IntN(520))
			if i%5 == 0 {
				add(name, slash, flag, requested, size, mode, -uid-1, mtime,
					i%2 == 0, true, false, 0, 0, 0, 0)
			}
		}
	}
	if err := writer.Flush(); err != nil {
		t.Fatal(err)
	}
}
