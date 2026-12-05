package bufio

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

var fixtureWriteError = errors.New("fixture writer error")

func showBytes(data []byte) string {
	parts := make([]string, len(data))
	for i, value := range data {
		parts[i] = strconv.Itoa(int(value))
	}
	return "[" + strings.Join(parts, ",") + "]"
}

type fixtureWriter struct {
	plans []int
	calls []string
}

func (w *fixtureWriter) respond(prefix string, data []byte) (int, error) {
	w.calls = append(w.calls, prefix+showBytes(data))
	mode := 0
	if len(w.plans) != 0 {
		mode = w.plans[0]
		w.plans = w.plans[1:]
	}
	switch mode {
	case 1:
		return max(1, len(data)/2), nil
	case 2:
		return len(data) / 2, fixtureWriteError
	case 3:
		return len(data), fixtureWriteError
	case 4:
		return 0, fixtureWriteError
	default:
		return len(data), nil
	}
}

func (w *fixtureWriter) Write(data []byte) (int, error) { return w.respond("w", data) }

type fixtureStringWriter struct{ *fixtureWriter }

func (w fixtureStringWriter) WriteString(data string) (int, error) {
	return w.respond("s", []byte(data))
}

func TestGoLeanWriterSmall(t *testing.T) {
	dir := os.Getenv("GOLEAN_BUFIO_WRITER_SMALL_DIR")
	data, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	errs := []error{nil, fixtureWriteError, io.ErrShortWrite}
	var output strings.Builder
	for i, row := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var size, count, sticky, stringWriter, value, codepoint int
		plans := [5]int{}
		_, err := fmt.Sscan(row, &size, &count, &sticky, &stringWriter, &value, &codepoint,
			&plans[0], &plans[1], &plans[2], &plans[3], &plans[4])
		if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		makeWriter := func() (*Writer, *fixtureWriter) {
			upstream := &fixtureWriter{plans: plans[:]}
			var destination io.Writer = upstream
			if stringWriter == 1 {
				destination = fixtureStringWriter{upstream}
			}
			buffer := make([]byte, size)
			for i := range count {
				buffer[i] = byte(i)
			}
			return &Writer{buf: buffer, n: count, err: errs[sticky], wr: destination}, upstream
		}
		render := func(n int, gotError error, b *Writer, upstream *fixtureWriter) string {
			if gotError != b.err {
				t.Fatalf("row %d: returned error %v and stored error %v differ", i, gotError, b.err)
			}
			errorID := -1
			for i, want := range errs {
				if gotError == want {
					errorID = i
				}
			}
			return fmt.Sprintf("%d %d %s %s", n, errorID, showBytes(b.buf[:b.n]), strings.Join(upstream.calls, ","))
		}
		b, upstream := makeWriter()
		view := b.AvailableBuffer()
		if len(view) != 0 || cap(view) != size-count {
			t.Fatalf("row %d: available buffer has len %d cap %d, want len 0 cap %d", i, len(view), cap(view), size-count)
		}
		if cap(view) > 0 {
			marked := append(view, 255)
			if &marked[0] != &b.buf[count] || b.buf[count] != 255 {
				t.Fatalf("row %d: available view does not alias buffer tail", i)
			}
		}
		available := fmt.Sprintf("%d %d %d", count, len(view), cap(view))
		b, upstream = makeWriter()
		flush := render(0, b.Flush(), b, upstream)
		b, upstream = makeWriter()
		single := render(0, b.WriteByte(byte(value)), b, upstream)
		if sticky != 0 {
			if len(upstream.calls) != 0 || b.n != count {
				t.Fatalf("row %d: sticky WriteByte changed writer", i)
			}
			b, upstream = makeWriter()
			if b.Flush() != errs[sticky] || len(upstream.calls) != 0 || b.n != count {
				t.Fatalf("row %d: sticky Flush changed writer", i)
			}
		}
		b, upstream = makeWriter()
		r := rune(codepoint)
		n, writeError := b.WriteRune(r)
		writtenRune := render(n, writeError, b, upstream)
		if uint32(r) < 128 {
			asByte, byteUpstream := makeWriter()
			byteError := asByte.WriteByte(byte(r))
			if byteError != writeError || !bytes.Equal(b.buf[:b.n], asByte.buf[:asByte.n]) ||
				strings.Join(upstream.calls, ",") != strings.Join(byteUpstream.calls, ",") ||
				(n == 1) != (byteError == nil) {
				t.Fatalf("row %d: ASCII WriteRune disagrees with WriteByte", i)
			}
		}
		fmt.Fprintln(&output, strings.Join([]string{available, flush, single, writtenRune}, " | "))
	}
	if err := os.WriteFile(filepath.Join(dir, "output"), []byte(output.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
