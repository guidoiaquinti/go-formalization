package io_test

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

type goLeanReader func([]byte) (int, error)
type goLeanWriter func([]byte) (int, error)

func (f goLeanReader) Read(p []byte) (int, error)  { return f(p) }
func (f goLeanWriter) Write(p []byte) (int, error) { return f(p) }

func TestGoLeanCopyBufferCore(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_COPY_BUFFER_CORE_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	failures := []error{nil, io.EOF, errors.New("source error"), errors.New("writer error"), io.ErrShortWrite}
	scan := bufio.NewScanner(file)
	profiles := 0
	for scan.Scan() {
		profiles++
		wire := strings.NewReader(scan.Text())
		var want, tag, wantReads, wantWrites int
		if _, err := fmt.Fscan(wire, &want, &tag, &wantReads, &wantWrites); err != nil {
			t.Fatal(err)
		}
		scratch := make([]byte, 12)
		var writeCount, writeError, reads, writes int
		r := goLeanReader(func(p []byte) (int, error) {
			reads++
			if reads > wantReads || len(p) != len(scratch) || &p[0] != &scratch[0] {
				t.Fatalf("profile %d: unexpected call or scratch", profiles)
			}
			var n, readError int
			_, err := fmt.Fscan(wire, &n, &readError, &writeCount, &writeError)
			if err == io.EOF {
				return 0, io.EOF
			}
			if err != nil {
				t.Fatal(err)
			}
			for i := range p[:n] {
				p[i] = byte(i + 1)
			}
			return n, failures[readError]
		})
		w := goLeanWriter(func(p []byte) (int, error) {
			writes++
			for i, b := range p {
				if b != byte(i+1) {
					t.Fatalf("profile %d: unexpected byte %d", profiles, b)
				}
			}
			return writeCount, failures[writeError]
		})
		n, err := io.GoLeanCopyBuffer(w, r, scratch)
		errMatches := err != nil && err.Error() == "invalid write result"
		if tag < len(failures) {
			errMatches = err == failures[tag]
		}
		if n != int64(want) || !errMatches || reads != wantReads || writes != wantWrites {
			t.Fatalf("profile %d %q: got (%d %v calls:%d/%d), want (%d tag=%d calls:%d/%d)", profiles, scan.Text(), n, err, reads, writes, want, tag, wantReads, wantWrites)
		}
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	if profiles != 50406 {
		t.Fatalf("read %d profiles, want 50406", profiles)
	}
}
