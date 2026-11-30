package suffixarray

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

type placeWord interface{ ~int32 | ~int64 }

func placeRuns[T placeWord](values []T) string {
	var cells []string
	for i, v := range values {
		if i == 0 || values[i-1] != v {
			cells = append(cells, fmt.Sprintf("%d:%d", i, v))
		}
	}
	return strings.Join(cells, ",")
}

func placeNative[T placeWord, S ~byte | placeWord](text []S, size, mode int, run func([]S, []T, []T, []T) int) string {
	work := make([]T, len(text), len(text)+2)
	work = append(work, 95, 96)
	bucket := make([]T, size, size+2)
	for i := range size {
		bucket[i] = 90
	}
	bucket = append(bucket, 93, 94)
	var freq []T
	if mode != 0 {
		freq = make([]T, size, size+2)
		if mode == 1 {
			for i := range size {
				freq[i] = 90
			}
			freq[0] = -1
		} else {
			for _, b := range text {
				freq[b]++
			}
		}
		freq = append(freq, 91, 92)
	}
	callFreq := freq
	if mode != 0 {
		callFreq = freq[:size]
	}
	count := run(text, work[:len(text)], callFreq, bucket[:size])
	return fmt.Sprintf("%d/%s/%s/%s", count, placeRuns(work), placeRuns(bucket), placeRuns(freq))
}

func TestGoLeanLmsPlacement(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_SUFFIX_LMS_PLACEMENT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for i := 0; ; i++ {
		var c struct {
			Text       []byte
			Mode, Size int
			Want       string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned LMS placement rows", i)
				return
			}
			t.Fatal(err)
		}
		x, y := make([]int32, len(c.Text)), make([]int64, len(c.Text))
		for j, b := range c.Text {
			x[j], y[j] = int32(b), int64(b)
		}
		orig := bytes.Clone(c.Text)
		got := strings.Join([]string{
			placeNative(c.Text, 256, c.Mode, placeLMS_8_32), placeNative(c.Text, 256, c.Mode, placeLMS_8_64),
			placeNative(x, c.Size, c.Mode, placeLMS_32), placeNative(y, c.Size, c.Mode, placeLMS_64),
		}, "|")
		if !bytes.Equal(c.Text, orig) {
			t.Fatalf("row %d changed byte text", i)
		}
		for j, b := range orig {
			if x[j] != int32(b) || y[j] != int64(b) {
				t.Fatalf("row %d changed integer text", i)
			}
		}
		if got != c.Want {
			t.Fatalf("row %d %+v yielded %q", i, c, got)
		}
	}
}
