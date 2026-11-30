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

type induceWord interface{ ~int32 | ~int64 }

func induceRuns[T induceWord](values []T) string {
	var cells []string
	for i, v := range values {
		if i == 0 || values[i-1] != v {
			cells = append(cells, fmt.Sprintf("%d:%d", i, v))
		}
	}
	return strings.Join(cells, ",")
}

func induceNative[T induceWord, S ~byte | induceWord](text []S, init []int, size, mode int, run func([]S, []T, []T, []T)) string {
	work := make([]T, len(text), len(text)+2)
	for i, v := range init {
		work[i] = T(v)
	}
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
	run(text, work[:len(text)], callFreq, bucket[:size])
	return fmt.Sprintf("%s/%s/%s", induceRuns(work), induceRuns(bucket), induceRuns(freq))
}

func TestGoLeanInduceSub(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_SUFFIX_INDUCE_SUB"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for i := 0; ; i++ {
		var c struct {
			Text        []byte
			Mode, Size  int
			Left, Right []int
			Want        string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned substring induced pass rows", i)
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
			induceNative(c.Text, c.Left, 256, c.Mode, induceSubL_8_32), induceNative(c.Text, c.Left, 256, c.Mode, induceSubL_8_64),
			induceNative(x, c.Left, c.Size, c.Mode, induceSubL_32), induceNative(y, c.Left, c.Size, c.Mode, induceSubL_64),
			induceNative(c.Text, c.Right, 256, c.Mode, induceSubS_8_32), induceNative(c.Text, c.Right, 256, c.Mode, induceSubS_8_64),
			induceNative(x, c.Right, c.Size, c.Mode, induceSubS_32), induceNative(y, c.Right, c.Size, c.Mode, induceSubS_64),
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
