package suffixarray

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type recurseWord interface{ ~int32 | ~int64 }

func observeRecurse[T recurseWord](t *testing.T, ids []byte, midLen, oldLen int, call func([]T, []T, int, int)) string {
	t.Helper()
	n := len(ids)
	sa := make([]T, 2*n+midLen+2)
	for i := range n {
		sa[i] = 79
	}
	middle := sa[n : n+midLen]
	for i := range middle {
		middle[i] = 73
	}
	tail := sa[n+midLen : 2*n+midLen]
	bins := 1
	for i, id := range ids {
		tail[i] = T(id)
		bins = max(bins, int(id)+1)
	}
	old := make([]T, oldLen+2)
	for i := range oldLen {
		old[i] = 71
	}
	sa[len(sa)-2], sa[len(sa)-1] = 91, 92
	old[oldLen], old[oldLen+1] = 93, 94
	beforeMiddle, beforeOld := slices.Clone(middle), slices.Clone(old[:oldLen])
	call(sa[:len(sa)-2], old[:oldLen], n, bins)
	if sa[len(sa)-2] != 91 || sa[len(sa)-1] != 92 || old[oldLen] != 93 || old[oldLen+1] != 94 {
		t.Fatal("changed spare backing")
	}
	for i, v := range tail {
		if v != T(ids[i]) {
			t.Fatal("changed packed input")
		}
	}
	storage := "fresh"
	switch {
	case oldLen > 0 && old[0] == -1:
		storage = "old"
		if !slices.Equal(middle, beforeMiddle) {
			t.Fatal("changed unselected middle")
		}
	case midLen > 0 && middle[0] == -1:
		storage = "middle"
		if !slices.Equal(old[:oldLen], beforeOld) {
			t.Fatal("changed unselected old scratch")
		}
	default:
		if !slices.Equal(middle, beforeMiddle) || !slices.Equal(old[:oldLen], beforeOld) {
			t.Fatal("changed unselected scratch")
		}
	}
	head := func(values []T) string {
		if len(values) == 0 {
			return "-"
		}
		return strconv.FormatInt(int64(values[0]), 10)
	}
	wire := func(values []T) string {
		out := make([]string, len(values))
		for i, v := range values {
			out[i] = strconv.FormatInt(int64(v), 10)
		}
		return strings.Join(out, ",")
	}
	return fmt.Sprintf("%s/%s/%s/%s/%s", storage, head(old[:oldLen]), head(middle), wire(sa[:n]), wire(tail))
}

func TestGoLeanSuffixRecurse(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_SUFFIX_RECURSE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for i := 0; ; i++ {
		var c struct {
			IDs         []byte
			Middle, Old int
			Want        string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned recursive suffix rows", i)
				return
			}
			t.Fatal(err)
		}
		a := observeRecurse(t, c.IDs, c.Middle, c.Old, recurse_32)
		b := observeRecurse(t, c.IDs, c.Middle, c.Old, recurse_64)
		if got := a + "|" + b; got != c.Want {
			t.Fatalf("row %d %+v yielded %q", i, c, got)
		}
	}
}
