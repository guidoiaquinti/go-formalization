package suffixarray

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

type assignWord interface{ ~int32 | ~int64 }
type assignmentFixture struct {
	Text          []byte
	Starts, Order []int
	Want          string
}

func TestGoLeanAssignID(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_SUFFIX_ASSIGN_ID"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var row assignmentFixture
		if err := d.Decode(&row); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows", i)
				return
			}
			t.Fatal(err)
		}
		got := strings.Join([]string{
			assignNative(row, row.Text, length_8_32, assignID_8_32),
			assignNative(row, row.Text, length_8_64, assignID_8_64),
			assignNative(row, assignConvert[int32](row.Text), length_32, assignID_32),
			assignNative(row, assignConvert[int64](row.Text), length_64, assignID_64),
		}, "|")
		oracle := assignOracle(row)
		if want := strings.Repeat(oracle+"|", 3) + oracle; got != row.Want || got != want {
			t.Fatalf("row %d %+v: Go %q, Lean %q, independent oracle %q", i, row, got, row.Want, want)
		}
	}
}

func assignConvert[T assignWord](data []byte) []T {
	out := make([]T, len(data))
	for i, b := range data {
		out[i] = T(b) * 524289
	}
	return out
}

func assignInitial[T assignWord](row assignmentFixture) []T {
	n := len(row.Text)
	a := make([]T, n+2)
	for i, pos := range row.Order {
		a[n-len(row.Order)+i] = T(pos)
	}
	a[n], a[n+1] = 91, 92
	return a
}

func assignNative[T assignWord, S ~byte | assignWord](row assignmentFixture, text []S,
	length func([]S, []T, int), apply func([]S, []T, int) int) string {
	n := len(text)
	a := assignInitial[T](row)
	length(text, a[:n], len(row.Order))
	return assignWire(apply(text, a[:n], len(row.Order)), a)
}

func assignOracle(row assignmentFixture) string {
	a := assignInitial[int64](row)
	id := 0
	var previous []byte
	end := make(map[int]int, len(row.Starts))
	for i, start := range row.Starts {
		end[start] = start
		if i+1 < len(row.Starts) {
			end[start] = row.Starts[i+1] + 1
		}
	}
	for _, pos := range row.Order {
		key := row.Text[pos:end[pos]]
		if id == 0 || !bytes.Equal(key, previous) {
			id++
		}
		previous = key
		a[pos/2] = int64(id)
	}
	return assignWire(id, a)
}

func assignWire[T assignWord](id int, a []T) string {
	values := make([]string, len(a))
	for i, v := range a {
		values[i] = strconv.FormatInt(int64(v), 10)
	}
	return fmt.Sprintf("%d:%s", id, strings.Join(values, ","))
}
