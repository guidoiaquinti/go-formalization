package suffixarray

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type saisWord interface{ ~int32 | ~int64 }

func observeSais[T saisWord, S ~byte | saisWord](t *testing.T, text []S, bins, head, geometry int, call func([]S, int, []T, []T)) string {
	t.Helper()
	tmpLen := bins
	switch geometry {
	case 1:
		tmpLen = 2 * bins
	case 2:
		tmpLen = 2*bins + len(text)
	}
	tmp := make([]T, tmpLen+2)
	for j := range tmpLen {
		tmp[j] = 79
	}
	tmp[0], tmp[tmpLen], tmp[tmpLen+1] = T(head), 91, 92
	sa := make([]T, len(text)+2)
	sa[len(text)], sa[len(text)+1] = 93, 94
	original := slices.Clone(text)
	call(text, bins, sa[:len(text)], tmp[:tmpLen])
	if !slices.Equal(text, original) || tmp[tmpLen] != 91 || tmp[tmpLen+1] != 92 || sa[len(text)] != 93 || sa[len(text)+1] != 94 {
		t.Fatal("modified source or spare backing")
	}
	if len(text) <= 1 {
		for _, v := range tmp[1:tmpLen] {
			if v != 79 {
				t.Fatal("trivial sort modified scratch")
			}
		}
	}
	suffixes := make([]string, len(text))
	for j, v := range sa[:len(text)] {
		suffixes[j] = strconv.FormatInt(int64(v), 10)
	}
	return fmt.Sprintf("%d:%s", tmp[0], strings.Join(suffixes, ","))
}

func TestGoLeanSais(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_SUFFIX_SAIS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for i := 0; ; i++ {
		var c struct {
			Text                  []byte
			Offset, Head, Scratch int
			Want                  string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned SA-IS rows", i)
				return
			}
			t.Fatal(err)
		}
		x, y := make([]int32, len(c.Text)), make([]int64, len(c.Text))
		bins := 1
		for j, b := range c.Text {
			value := int(b) + c.Offset
			bins = max(bins, value+1)
			x[j], y[j] = int32(value), int64(value)
		}
		got := strings.Join([]string{
			observeSais(t, bytes.Clone(c.Text), 256, c.Head, c.Scratch, sais_8_32),
			observeSais(t, bytes.Clone(c.Text), 256, c.Head, c.Scratch, sais_8_64),
			observeSais(t, x, bins, c.Head, c.Scratch, sais_32),
			observeSais(t, y, bins, c.Head, c.Scratch, sais_64),
		}, "|")
		if got != c.Want {
			t.Fatalf("row %d %+v yielded %q", i, c, got)
		}
	}
}
