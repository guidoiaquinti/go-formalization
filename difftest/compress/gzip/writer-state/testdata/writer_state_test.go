package gzip

import (
	"bytes"
	"compress/flate"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
	"time"
)

func TestGoLeanGzipWriterState(t *testing.T) {
	var rows strings.Builder
	var first, second bytes.Buffer
	sentinel := errors.New("old writer error")
	compressor, err := flate.NewWriter(io.Discard, DefaultCompression)
	if err != nil {
		t.Fatal(err)
	}
	observe := func(level, initialized int) {
		fmt.Fprintf(&rows, "%d %d|", level, initialized)
		render := func(z *Writer, sinkID, wantLevel int, wantCompressor *flate.Writer) {
			sink := &first
			if sinkID == 1 {
				sink = &second
			}
			clean := z.Comment == "" && z.Extra == nil && z.ModTime.IsZero() && z.Name == "" && z.buf == [10]byte{}
			if !clean || z.OS != 255 || z.w != sink || z.level != wantLevel || z.compressor != wantCompressor ||
				z.wroteHeader || z.closed || z.digest != 0 || z.size != 0 || z.err != nil {
				t.Fatalf("unexpected writer state at level %d: %+v", wantLevel, z)
			}
			fmt.Fprintf(&rows, "%d %d %d %t %t %t %d %d %t %t", sinkID, z.level, z.OS, z.compressor != nil,
				z.wroteHeader, z.closed, z.digest, z.size, z.err != nil, clean)
		}
		render(NewWriter(&first), 0, DefaultCompression, nil)
		rows.WriteString(" / ")
		z, err := NewWriterLevel(&first, level)
		if level < HuffmanOnly || level > BestCompression {
			want := fmt.Sprintf("gzip: invalid compression level: %d", level)
			if z != nil || err == nil || err.Error() != want {
				t.Fatalf("level %d: writer=%v error=%v want %q", level, z, err, want)
			}
			fmt.Fprintf(&rows, "err:%d", level)
		} else {
			if err != nil {
				t.Fatal(err)
			}
			render(z, 0, level, nil)
		}
		rows.WriteString(" / ")
		stale := Writer{Header: Header{Comment: "old", Extra: []byte{1}, ModTime: time.Unix(42, 0), Name: "old", OS: 3},
			w: &first, level: 6, wroteHeader: true, closed: true, buf: [10]byte{8}, digest: 42, size: 9, err: sentinel}
		if initialized != 0 {
			stale.compressor = compressor
		}
		withInit, withReset := stale, stale
		withInit.init(&second, level)
		render(&withInit, 1, level, stale.compressor)
		rows.WriteString(" / ")
		withReset.Reset(&second)
		render(&withReset, 1, 6, stale.compressor)
		if first.Len() != 0 || second.Len() != 0 {
			t.Fatal("constructor or reset wrote bytes")
		}
		rows.WriteByte('\n')
	}
	for i, level := range []int{math.MinInt, math.MinInt + 1, -4, -3, -2, -1, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 100, math.MaxInt - 2, math.MaxInt - 1, math.MaxInt, 99} {
		observe(level, i%2)
		observe(level, 1-i%2)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			level := int(random.Uint64())
			if j%2 == 0 {
				level = random.IntN(21) - 7
			}
			observe(level, j%2)
		}
	}
	stale := NewWriter(&first)
	if _, err := stale.Write([]byte("discard pending input")); err != nil {
		t.Fatal(err)
	}
	stale.Reset(&second)
	if _, err := stale.Write([]byte("fresh stream")); err != nil {
		t.Fatal(err)
	}
	if err := stale.Close(); err != nil {
		t.Fatal(err)
	}
	reader, err := NewReader(&second)
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(reader)
	if err != nil || string(got) != "fresh stream" {
		t.Fatalf("reset stream got %q, err=%v", got, err)
	}
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_GZIP_WRITER_STATE_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
