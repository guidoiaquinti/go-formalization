package zlib

import (
	"bytes"
	"compress/flate"
	"errors"
	"fmt"
	"hash/adler32"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func TestGoLeanZlibWriterState(t *testing.T) {
	var rows strings.Builder
	var first, second bytes.Buffer
	dictionaries := [][]byte{nil, {}, {'A', 'B'}}
	sentinel := errors.New("scripted writer error")
	compressor, err := flate.NewWriter(io.Discard, 6)
	if err != nil {
		t.Fatal(err)
	}
	digest := adler32.New()
	observe := func(level, dictKind, initialized int) {
		dict := dictionaries[dictKind]
		fmt.Fprintf(&rows, "%d %d %d|", level, dictKind, initialized)
		fresh := func(z *Writer, err error, level int, dict []byte) {
			if level < HuffmanOnly || level > BestCompression {
				want := fmt.Sprintf("zlib: invalid compression level: %d", level)
				if z != nil || err == nil || err.Error() != want {
					t.Fatalf("level %d: writer=%v error=%v want %q", level, z, err, want)
				}
				fmt.Fprintf(&rows, "err:%d", level)
				return
			}
			if err != nil || z == nil || z.w != &first || z.level != level ||
				(z.dict == nil) != (dict == nil) || !bytes.Equal(z.dict, dict) ||
				(len(dict) > 0 && &z.dict[0] != &dict[0]) || z.compressor != nil || z.digest != nil ||
				z.err != nil || z.scratch != [4]byte{} || z.wroteHeader || first.Len() != 0 {
				t.Fatalf("level %d: wrong lazy writer state", level)
			}
			render(z, 0, &rows)
		}
		fresh(NewWriter(&first), nil, DefaultCompression, nil)
		rows.WriteString(" / ")
		z, err := NewWriterLevel(&first, level)
		fresh(z, err, level, nil)
		rows.WriteString(" / ")
		z, err = NewWriterLevelDict(&first, level, dict)
		fresh(z, err, level, dict)
		rows.WriteString(" / ")
		z = &Writer{w: &first, level: 6, dict: dict, err: sentinel, scratch: [4]byte{1, 2, 3, 4}, wroteHeader: true}
		if initialized != 0 {
			digest.Write([]byte("previous"))
			z.compressor, z.digest = compressor, digest
		}
		z.Reset(&second)
		if z.w != &second || z.level != 6 || (z.dict == nil) != (dict == nil) || !bytes.Equal(z.dict, dict) ||
			(len(dict) > 0 && &z.dict[0] != &dict[0]) || z.err != nil || z.scratch != [4]byte{} || z.wroteHeader ||
			(initialized != 0 && (z.digest != digest || z.digest.Sum32() != 1 || z.compressor != compressor)) ||
			(initialized == 0 && (z.digest != nil || z.compressor != nil)) {
			t.Fatalf("Reset: wrong writer state for dictionary %d initialized %d", dictKind, initialized)
		}
		render(z, 1, &rows)
		rows.WriteByte('\n')
	}
	for i, level := range []int{math.MinInt, math.MinInt + 1, -4, -3, -2, -1, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 100, math.MaxInt - 2, math.MaxInt - 1, math.MaxInt, 99} {
		for dict := range dictionaries {
			observe(level, dict, (i+dict)%2)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			level := int(random.Uint64())
			if j%2 == 0 {
				level = random.IntN(21) - 7
			}
			observe(level, random.IntN(len(dictionaries)), j%2)
		}
	}
	// Reset an initialized compressor with pending input and observe where
	// the next complete stream is written.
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
	if err := os.WriteFile(os.Getenv("GOLEAN_ZLIB_WRITER_STATE_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}

func render(w *Writer, sink int, rows *strings.Builder) {
	dict, digest := "-", "-"
	if w.dict != nil {
		dict = fmt.Sprint(len(w.dict))
	}
	if w.digest != nil {
		digest = fmt.Sprint(w.digest.Sum32())
	}
	fmt.Fprintf(rows, "%d %d %s %t %s %t %d,%d,%d,%d %t", sink, w.level, dict, w.compressor != nil,
		digest, w.err != nil, w.scratch[0], w.scratch[1], w.scratch[2], w.scratch[3], w.wroteHeader)
}
