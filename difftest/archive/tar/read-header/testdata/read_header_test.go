package tar

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

var goLeanHeaderSourceError = errors.New("scripted tar header source")

type goLeanHeaderSource struct {
	data   []byte
	pos    int
	failAt int
	chunk  int
}

func (s *goLeanHeaderSource) Read(b []byte) (int, error) {
	if s.pos >= len(s.data) {
		return 0, io.EOF
	}
	end := min(len(s.data), s.pos+min(len(b), s.chunk))
	if s.failAt >= 0 {
		if s.pos >= s.failAt {
			return 0, goLeanHeaderSourceError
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
	case ErrHeader:
		return "header"
	case goLeanHeaderSourceError:
		return "source"
	default:
		panic(err)
	}
}

func goLeanBytes(text string) string {
	numbers := make([]string, len(text))
	for i, b := range []byte(text) {
		numbers[i] = strconv.Itoa(int(b))
	}
	return strings.Join(numbers, ",")
}

func goLeanSeconds(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	return strconv.FormatInt(t.Unix(), 10)
}

func goLeanHeaderText(h *Header) string {
	return fmt.Sprintf("[%s]:[%s]:%d:%d:%d:%d:%d:%d:%d:[%s]:[%s]:%d:%d:%s:%s",
		goLeanBytes(h.Name), goLeanBytes(h.Linkname), h.Typeflag, h.Size, h.Mode,
		h.Uid, h.Gid, h.ModTime.Unix(), h.Format, goLeanBytes(h.Uname), goLeanBytes(h.Gname),
		h.Devmajor, h.Devminor, goLeanSeconds(h.AccessTime), goLeanSeconds(h.ChangeTime))
}

func goLeanHeaderNumber(field []byte, value int64) {
	if value >= 0 {
		copy(field, fmt.Sprintf("%0*o", len(field)-1, value))
		return
	}
	word := uint64(value)
	for i := range field {
		shift := 8 * (len(field) - 1 - i)
		field[i] = 255
		if shift < 64 {
			field[i] = byte(word >> shift)
		}
	}
	field[0] |= 128
}

func TestGoLeanTarReadHeader(t *testing.T) {
	out, err := os.Create(os.Getenv("GOLEAN_TAR_READ_HEADER"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	writer := bufio.NewWriter(out)
	add := func(kind, frame, failAt, old, chunk, identifier, size, mode, owner int, signed bool) {
		var frameBlock block
		name := "file" + strconv.Itoa(identifier)
		h := Header{Name: name, Size: int64(size), Mode: int64(mode), Uid: owner, Gid: 42,
			Typeflag: TypeReg, ModTime: time.Unix(int64(identifier), 0)}
		if identifier%7 == 0 {
			h.Typeflag, h.Linkname = TypeSymlink, "local-target"
		}
		copy(frameBlock[:100], name)
		copy(frameBlock[157:257], h.Linkname)
		frameBlock[156] = h.Typeflag
		for _, field := range []struct {
			offset, width int
			value         int64
		}{
			{100, 8, h.Mode}, {108, 8, int64(h.Uid)}, {116, 8, int64(h.Gid)}, {124, 12, h.Size}, {136, 12, h.ModTime.Unix()},
		} {
			goLeanHeaderNumber(frameBlock[field.offset:field.offset+field.width], field.value)
		}
		if kind != 0 {
			h.Uname, h.Gname, h.Devmajor, h.Devminor = "user", "group", 13, 19
			copy(frameBlock[265:297], h.Uname)
			copy(frameBlock[297:329], h.Gname)
			goLeanHeaderNumber(frameBlock[329:337], h.Devmajor)
			goLeanHeaderNumber(frameBlock[337:345], h.Devminor)
		}
		if kind == 1 {
			copy(frameBlock[257:265], "ustar\x0000")
			if identifier%2 == 0 {
				copy(frameBlock[345:500], "local/prefix")
				h.Name = "local/prefix/" + name
			}
			h.Format = FormatUSTAR | FormatPAX
		}
		if kind == 2 {
			copy(frameBlock[257:265], "ustar  \x00")
			h.Format = FormatGNU
			if identifier%2 == 0 {
				h.AccessTime = time.Unix(-200, 0)
				goLeanHeaderNumber(frameBlock[345:357], -200)
			}
			if identifier%3 == 0 {
				h.ChangeTime = time.Unix(345, 0)
				goLeanHeaderNumber(frameBlock[357:369], 345)
			}
		}

		checksum := 8 * int(' ')
		for i, b := range frameBlock {
			if i < 148 || i >= 156 {
				checksum += int(b)
				if signed && b >= 128 {
					checksum -= 256
				}
			}
		}
		if frame == 7 {
			checksum++
		}
		copy(frameBlock[148:156], fmt.Sprintf("%06o\x00 ", checksum))
		var stream []byte
		wantRead, wantStatus, wantHeader := 512, "ok", goLeanHeaderText(&h)
		switch frame {
		case 0:
			stream = append(frameBlock[:], 11, 12, 13)
		case 1:
			stream, wantRead, wantStatus, wantHeader = nil, 0, "eof", "-"
		case 2:
			stream, wantRead, wantStatus, wantHeader = frameBlock[:511], 511, "unexpected", "-"
		case 3:
			stream, wantRead, wantStatus, wantHeader = make([]byte, 512), 512, "eof", "-"
		case 4:
			stream, wantRead, wantStatus, wantHeader = make([]byte, 1024), 1024, "eof", "-"
		case 5:
			stream, wantRead, wantStatus, wantHeader = make([]byte, 513), 513, "unexpected", "-"
		case 6:
			stream = append(make([]byte, 512), frameBlock[:]...)
			wantRead, wantStatus, wantHeader = 1024, "header", "-"
		case 7:
			stream, wantStatus, wantHeader = frameBlock[:], "header", "-"
		}
		if failAt >= 0 && failAt < wantRead {
			wantRead, wantStatus, wantHeader = failAt, "source", "-"
		}
		if failAt == wantRead && wantRead < len(stream) && wantStatus != "ok" {
			wantStatus = "source"
		}
		source := &goLeanHeaderSource{data: stream, failAt: failAt, chunk: chunk}
		tr := NewReader(source)
		for i := range tr.blk {
			tr.blk[i] = byte(old)
		}
		tr.pad, tr.err = 17, io.EOF
		initialReader := tr.curr
		header, raw, err := tr.readHeader()
		if tr.curr != initialReader || tr.pad != 17 || tr.err != io.EOF {
			t.Fatal("readHeader changed surrounding reader state")
		}
		text := "-"
		if header != nil {
			if raw != &tr.blk {
				t.Fatal("readHeader did not return the live scratch block")
			}
			text = goLeanHeaderText(header)
		} else if raw != nil {
			t.Fatal("readHeader returned a scratch block on a framing error")
		}
		status := goLeanStatus(err)
		if status != wantStatus || source.pos != wantRead || text != wantHeader {
			t.Fatalf("kind %d frame %d fail %d: got %s:%d:%s, want %s:%d:%s", kind, frame, failAt, status, source.pos, text, wantStatus, wantRead, wantHeader)
		}
		var expected block
		if wantRead <= 512 {
			for i := range expected {
				expected[i] = byte(old)
			}
			copy(expected[:], stream[:wantRead])
		} else {
			copy(expected[:], stream[512:wantRead])
		}
		if expected != tr.blk {
			t.Fatal("readHeader changed bytes outside the prescribed scratch block writes")
		}
		sum, weighted := 0, 0
		for i, b := range tr.blk {
			sum += int(b)
			weighted += (i + 1) * int(b)
		}
		fmt.Fprintf(writer, "%d %d %d", len(stream), failAt, old)
		for i, b := range stream {
			if b != 0 {
				fmt.Fprintf(writer, " %d %d", i, b)
			}
		}
		fmt.Fprintf(writer, "\t%s:%d:%d:%d:%s\n", status, source.pos, sum, weighted, text)
	}
	for kind := range 3 {
		for frame := range 8 {
			for _, fail := range []int{-1, 0, 1, 511, 512, 513, 1023, 1024} {
				for _, chunk := range []int{1, 37, 512} {
					add(kind, frame, fail, 165, chunk, 2, 511, 0644, 17, kind == 2)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for i := range 16800 {
			kind := random.IntN(3)
			owner := random.IntN(128)
			if kind == 2 && i%4 == 0 {
				owner = -owner - 1
			}
			frame, fail := 0, -1
			if i%6 == 0 {
				frame = 1 + random.IntN(7)
			}
			if i%7 == 0 {
				fail = random.IntN(1025)
			}
			add(kind, frame, fail, random.IntN(256), random.IntN(512)+1, random.IntN(1<<24),
				random.IntN(700), random.IntN(512), owner, i%2 == 0)
		}
	}
	if err := writer.Flush(); err != nil {
		t.Fatal(err)
	}
}
