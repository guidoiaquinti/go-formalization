package io_test

import (
	"errors"
	"io"
	"testing"
	"time"
)

func TestGoLeanReviewPipeEndpoints(t *testing.T) {
	first := errors.New("first close")
	second := errors.New("second close")
	for _, tc := range []struct {
		name   string
		reader bool
		close  func(*io.PipeReader, *io.PipeWriter) error
		probe  func(*io.PipeReader, *io.PipeWriter) (int, error)
		want   error
	}{
		{"reader close", true, func(r *io.PipeReader, w *io.PipeWriter) error { return r.Close() },
			func(r *io.PipeReader, w *io.PipeWriter) (int, error) { return w.Write(nil) }, io.ErrClosedPipe},
		{"writer close", false, func(r *io.PipeReader, w *io.PipeWriter) error { return w.Close() },
			func(r *io.PipeReader, w *io.PipeWriter) (int, error) { return r.Read(nil) }, io.EOF},
		{"reader close with error", true, func(r *io.PipeReader, w *io.PipeWriter) error { return r.CloseWithError(first) },
			func(r *io.PipeReader, w *io.PipeWriter) (int, error) { return w.Write(nil) }, first},
		{"writer close with error", false, func(r *io.PipeReader, w *io.PipeWriter) error { return w.CloseWithError(first) },
			func(r *io.PipeReader, w *io.PipeWriter) (int, error) { return r.Read(nil) }, first},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, w := io.Pipe()
			defer r.Close()
			defer w.Close()
			if err := tc.close(r, w); err != nil {
				t.Fatal(err)
			}
			n, err := tc.probe(r, w)
			if n != 0 || err != tc.want {
				t.Fatalf("probe = (%d, %v), want (0, %v)", n, err, tc.want)
			}
			// A replacement error from a second close must never reach the peer.
			if tc.reader {
				if err := r.CloseWithError(second); err != nil {
					t.Fatal(err)
				}
			} else if err := w.CloseWithError(second); err != nil {
				t.Fatal(err)
			}
			n, err = tc.probe(r, w)
			accept := func(n int, err error) bool { return n == 0 && err == tc.want }
			if !accept(n, err) || accept(0, second) {
				t.Fatalf("repeated close probe = (%d, %v), want (0, %v)", n, err, tc.want)
			}
		})
	}
	for _, tc := range []struct {
		name  string
		read  func(*io.PipeReader, []byte) (int, error)
		write func(*io.PipeWriter, []byte) (int, error)
	}{
		{"public transfer", (*io.PipeReader).Read, (*io.PipeWriter).Write},
		{"private transfer", io.GoLeanPrivatePipeRead, io.GoLeanPrivatePipeWrite},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, w := io.Pipe()
			defer r.Close()
			defer w.Close()
			deadline := time.AfterFunc(5*time.Second, func() { r.Close(); w.Close() })
			defer deadline.Stop()
			type result struct {
				n   int
				err error
			}
			written := make(chan result, 1)
			go func() {
				n, err := tc.write(w, []byte{0xff, 0, 'z'})
				written <- result{n, err}
			}()
			buf := []byte{91, 92, 93, 94}
			n, err := tc.read(r, buf[1:3])
			acceptRead := func(n int, err error, data string) bool {
				return n == 2 && err == nil && data == "\x5b\xff\x00\x5e"
			}
			if !acceptRead(n, err, string(buf)) || acceptRead(2, nil, "\x5b\x00\xff\x5e") {
				t.Fatalf("read = (%d, %v), buffer %x", n, err, buf)
			}
			if err := r.CloseWithError(first); err != nil {
				t.Fatal(err)
			}
			got := <-written
			acceptWrite := func(got result) bool { return got == (result{2, first}) }
			if !acceptWrite(got) || acceptWrite(result{3, first}) || acceptWrite(result{0, first}) {
				t.Fatalf("interrupted write = %+v, want (2, %v)", got, first)
			}
		})
	}
	for _, interrupted := range []bool{false, true} {
		name, capacities := "complete", []int{1, 0, 2, 4}
		if interrupted {
			name, capacities = "interrupted", capacities[:3]
		}
		t.Run("private acknowledgments "+name, func(t *testing.T) {
			r, w := io.Pipe()
			defer r.Close()
			defer w.Close()
			deadline := time.AfterFunc(5*time.Second, func() { r.Close(); w.Close() })
			defer deadline.Stop()
			type result struct {
				n   int
				err error
			}
			written := make(chan result, 1)
			go func() {
				n, err := io.GoLeanPrivatePipeWrite(w, []byte("ABCD"))
				written <- result{n, err}
			}()
			var output []byte
			for i, capacity := range capacities {
				buf := make([]byte, capacity)
				n, err := io.GoLeanPrivatePipeRead(r, buf)
				want := []int{1, 0, 2, 1}[i]
				if n != want || err != nil {
					t.Fatalf("read %d = (%d, %v), want (%d, nil)", i+1, n, err, want)
				}
				output = append(output, buf[:n]...)
			}
			want, wantOutput := result{4, nil}, "ABCD"
			if interrupted {
				if err := r.CloseWithError(first); err != nil {
					t.Fatal(err)
				}
				want, wantOutput = result{3, first}, "ABC"
			}
			if got := <-written; got != want || string(output) != wantOutput {
				t.Fatalf("write = %+v, output %q, want %+v and %q", got, output, want, wantOutput)
			}
		})
	}
}
