package suffixarray

import (
	"encoding/gob"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

type lmsWord interface{ ~int32 | ~int64 }

type lmsFixture struct {
	Text                []byte
	Starts, Permutation []int
	Want                string
}

func TestGoLeanLmsLengthUnmap(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_SUFFIX_LMS_LENGTH_UNMAP"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for row := 0; ; row++ {
		var f lmsFixture
		if err := dec.Decode(&f); err != nil {
			if err == io.EOF && row != 0 {
				t.Logf("%d native rows per declaration", row)
				return
			}
			t.Fatal(err)
		}
		out := []string{
			lmsNative(f, f.Text, length_8_32, unmap_8_32), lmsNative(f, f.Text, length_8_64, unmap_8_64),
			lmsNative(f, lmsConvert[int32](f.Text), length_32, unmap_32), lmsNative(f, lmsConvert[int64](f.Text), length_64, unmap_64),
		}
		want := []string{lmsOracle[int32](f, true, 4), lmsOracle[int64](f, true, 8), lmsOracle[int32](f, false, 4), lmsOracle[int64](f, false, 8)}
		if got, oracle := strings.Join(out, "|"), strings.Join(want, "|"); got != f.Want || got != oracle {
			t.Fatalf("row %d %+v: pinned %q Lean %q independent %q", row, f, got, f.Want, oracle)
		}
	}
}

func lmsConvert[T lmsWord](bytes []byte) []T {
	text := make([]T, len(bytes))
	for i, b := range bytes {
		text[i] = T(b) * 524289
	}
	return text
}

func lmsStorage[T lmsWord](textSize int) []T {
	back := make([]T, textSize+2)
	for i := range textSize {
		back[i] = -7
	}
	back[textSize], back[textSize+1] = 91, 92
	return back
}

func lmsNative[T lmsWord, S ~byte | lmsWord](f lmsFixture, text []S, length, unmap func([]S, []T, int)) string {
	n := len(text)
	left, right := lmsStorage[T](n), lmsStorage[T](n)
	for i, p := range f.Permutation {
		right[i] = T(p)
	}
	length(text, left[:n], len(f.Starts))
	unmap(text, right[:n], len(f.Starts))
	return lmsWords(left) + "/" + lmsWords(right)
}

func lmsOracle[T lmsWord](f lmsFixture, byteMode bool, wordBytes int) string {
	n := len(f.Text)
	left, right := lmsStorage[T](n), lmsStorage[T](n)
	for i, start := range f.Starts {
		if i == len(f.Starts)-1 {
			left[start/2] = 0
			continue
		}
		next := f.Starts[i+1]
		length := next - start + 1
		value := T(length)
		if byteMode && length <= wordBytes {
			var bits uint64
			for pos := start; pos <= next; pos++ {
				bits |= uint64(f.Text[pos]+1) << uint(8*(pos-start))
			}
			mask := ^uint64(0) >> uint(64-8*wordBytes)
			if inverse := (^bits) & mask; inverse >= uint64(n) {
				value = T(inverse)
			}
		}
		left[start/2] = value
	}
	for i, id := range f.Permutation {
		right[i] = T(f.Starts[id])
	}
	for i, start := range f.Starts {
		right[n-len(f.Starts)+i] = T(start)
	}
	return lmsWords(left) + "/" + lmsWords(right)
}

func lmsWords[T lmsWord](words []T) string {
	out := make([]string, len(words))
	for i, w := range words {
		out[i] = strconv.FormatInt(int64(w), 10)
	}
	return strings.Join(out, ",")
}
