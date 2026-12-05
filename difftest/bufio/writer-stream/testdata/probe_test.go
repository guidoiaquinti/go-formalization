package bufio

import (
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

type fixtureCopyWriter struct {
	*fixtureWriter
	count     int
	err       error
	delegated bool
}

func (w *fixtureCopyWriter) ReadFrom(io.Reader) (int64, error) {
	w.delegated = true
	return int64(w.count), w.err
}

type fixtureSource struct {
	data           []byte
	idle, terminal int
	requests       []byte
}

func (r *fixtureSource) Read(p []byte) (int, error) {
	r.requests = append(r.requests, byte(len(p)))
	if r.idle > 0 {
		r.idle--
		return 0, nil
	}
	n := copy(p, r.data)
	r.data = r.data[n:]
	if len(r.data) == 0 {
		switch {
		case r.terminal == 1 || r.terminal == 0 && n == 0:
			return n, io.EOF
		case r.terminal == 2:
			return n, fixtureWriteError
		}
	}
	return n, nil
}

func TestGoLeanWriterStream(t *testing.T) {
	dir := os.Getenv("GOLEAN_BUFIO_WRITER_STREAM_DIR")
	data, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	errs := []error{nil, fixtureWriteError, io.ErrShortWrite, io.EOF, io.ErrNoProgress}
	errorID := func(err error) int {
		for i, want := range errs {
			if err == want {
				return i
			}
		}
		return -1
	}
	var output strings.Builder
	for i, row := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var size, count, sticky, stringWriter, length, idle, terminal, delegate, delegateCount, delegateError int
		plans := [5]int{}
		_, err := fmt.Sscan(row, &size, &count, &sticky, &stringWriter, &length, &idle, &terminal, &delegate, &delegateCount, &delegateError, &plans[0], &plans[1], &plans[2], &plans[3], &plans[4])
		if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		makeWriter := func(forCopy bool) (*Writer, *fixtureWriter, *fixtureCopyWriter) {
			upstream := &fixtureWriter{plans: plans[:]}
			var destination io.Writer = upstream
			copyWriter := &fixtureCopyWriter{fixtureWriter: upstream, count: delegateCount, err: errs[delegateError]}
			if forCopy && delegate == 1 {
				destination = copyWriter
			} else if !forCopy && stringWriter == 1 {
				destination = fixtureStringWriter{upstream}
			}
			buffer := make([]byte, size)
			for i := range count {
				buffer[i] = byte(i)
			}
			return &Writer{buf: buffer, n: count, err: errs[sticky], wr: destination}, upstream, copyWriter
		}
		render := func(n int64, gotError error, b *Writer, upstream *fixtureWriter) string {
			return fmt.Sprintf("%d %d %d %s %s", n, errorID(gotError), errorID(b.err),
				showBytes(b.buf[:b.n]), strings.Join(upstream.calls, ","))
		}
		input := make([]byte, length)
		for j := range input {
			input[j] = byte(128 + j)
		}
		b, upstream, _ := makeWriter(false)
		n, writeError := b.Write(input)
		write := render(int64(n), writeError, b, upstream)
		b, upstream, _ = makeWriter(false)
		n, writeError = b.WriteString(string(input))
		writeString := render(int64(n), writeError, b, upstream)
		b, upstream, copyWriter := makeWriter(true)
		source := &fixtureSource{data: input, idle: idle, terminal: terminal}
		copied, copyError := b.ReadFrom(source)
		readFrom := render(copied, copyError, b, upstream)
		delegated := 0
		if copyWriter.delegated {
			delegated = 1
		}
		if sticky != 0 && (b.err != errs[sticky] || b.n != count || len(upstream.calls) != 0 ||
			len(source.requests) != 0 || copied != 0 || copyError != errs[sticky] || delegated != 0) {
			t.Fatalf("row %d: sticky ReadFrom changed state or performed I/O", i)
		}
		fmt.Fprintln(&output, strings.Join([]string{write, writeString, readFrom,
			fmt.Sprintf("%d %s", delegated, showBytes(source.requests))}, " | "))
	}
	if err := os.WriteFile(filepath.Join(dir, "output"), []byte(output.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
