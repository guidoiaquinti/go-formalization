package suffixarray

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanSuffixConstructQuery(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_SUFFIX_CONSTRUCT_QUERY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	saved := maxData32
	defer func() { maxData32 = saved }()
	patterns := []*regexp.Regexp{regexp.MustCompile("[ab]+"), regexp.MustCompile("a"), regexp.MustCompile("aa"), regexp.MustCompile("ab"), regexp.MustCompile("a[ab]+")}
	for i := 0; ; i++ {
		var c struct {
			Data             []byte
			Nil              bool
			Threshold, Limit int
			Want             string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned suffix rows", i)
				return
			}
			t.Fatal(err)
		}
		raw := c.Data
		if !c.Nil {
			raw = append(make([]byte, 0, len(raw)+3), raw...)
		}
		before := bytes.Clone(raw)
		maxData32 = c.Threshold
		idx := New(raw)
		if (idx.data == nil) != c.Nil || !bytes.Equal(idx.data, raw) || cap(idx.data) != cap(raw) ||
			len(raw) > 0 && &idx.data[0] != &raw[0] {
			t.Fatal("data view changed")
		}
		repr := 32
		if idx.sa.int32 == nil {
			repr = 64
		}
		if (idx.sa.int32 == nil) == (idx.sa.int64 == nil) || idx.sa.len() != len(raw) {
			t.Fatal("unexpected suffix storage")
		}
		lo, hi := make([]int32, len(raw)), make([]int64, len(raw))
		text_32(raw, lo)
		text_64(raw, hi)
		var native, from32, from64 []string
		for j := range raw {
			native = append(native, strconv.FormatInt(idx.sa.get(j), 10))
			from32 = append(from32, strconv.Itoa(int(lo[j])))
			from64 = append(from64, strconv.FormatInt(hi[j], 10))
		}
		cells := []string{strconv.Itoa(repr), strings.Join(native, ","), strings.Join(from32, ","), strings.Join(from64, ",")}
		for _, p := range patterns {
			result := idx.FindAllIndex(p, c.Limit)
			if result == nil {
				cells = append(cells, "nil")
				continue
			}
			list := make([]string, len(result))
			for j, m := range result {
				if len(m) != 2 {
					t.Fatal(m)
				}
				list[j] = fmt.Sprintf("%d:%d", m[0], m[1])
			}
			cells = append(cells, strings.Join(list, ","))
		}
		if !bytes.Equal(raw, before) {
			t.Fatal("source bytes changed")
		}
		if got := strings.Join(cells, "|"); got != c.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, c, got, c.Want)
		}
	}
}
