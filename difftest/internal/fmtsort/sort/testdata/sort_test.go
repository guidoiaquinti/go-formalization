package fmtsort_test

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"internal/fmtsort"
	"math"
	"math/rand"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanFmtSortSort(t *testing.T) {
	type words struct{ a, b uint64 }
	type pair struct{ a, b int64 }
	key := func(kind int, w words) any {
		switch kind {
		case 0:
			return int64(w.a)
		case 1:
			return w.a
		case 2:
			return math.Float64frombits(w.a)
		case 3:
			return complex(math.Float64frombits(w.a), math.Float64frombits(w.b))
		case 4:
			return w.a != 0
		case 5:
			return string(binary.BigEndian.AppendUint64(nil, w.a))
		case 6:
			return [2]int64{int64(w.a), int64(w.b)}
		default:
			return pair{int64(w.a), int64(w.b)}
		}
	}
	raw := func(k reflect.Value) words {
		switch k.Kind() {
		case reflect.Int64:
			return words{uint64(k.Int()), 0}
		case reflect.Uint64:
			return words{k.Uint(), 0}
		case reflect.Float64:
			return words{math.Float64bits(k.Float()), 0}
		case reflect.Complex128:
			return words{math.Float64bits(real(k.Complex())), math.Float64bits(imag(k.Complex()))}
		case reflect.Bool:
			if k.Bool() {
				return words{1, 0}
			}
			return words{}
		case reflect.String:
			return words{binary.BigEndian.Uint64([]byte(k.String())), 0}
		case reflect.Array:
			return words{uint64(k.Index(0).Int()), uint64(k.Index(1).Int())}
		default:
			return words{uint64(k.Field(0).Int()), uint64(k.Field(1).Int())}
		}
	}
	negInf, posInf := math.Float64bits(math.Inf(-1)), math.Float64bits(math.Inf(1))
	minusOne, nan := math.Float64bits(-1), math.Float64bits(math.NaN())
	ordered := [][]words{
		{{1 << 63, 0}, {^uint64(0), 0}, {0, 0}, {7, 0}, {1<<63 - 1, 0}},
		{{0, 0}, {1, 0}, {1 << 63, 0}, {^uint64(0), 0}},
		{{nan, 0}, {negInf, 0}, {minusOne, 0}, {1 << 63, 0}, {1, 0}, {posInf, 0}},
		{{nan, 0}, {negInf, 0}, {0, negInf}, {0, minusOne}, {0, 0}, {0, posInf}, {posInf, 0}},
		{{0, 0}, {1, 0}},
		{{0, 0}, {1, 0}, {1 << 56, 0}, {1 << 63, 0}, {^uint64(0), 0}},
		{{^uint64(0), 10}, {0, ^uint64(0)}, {0, 0}, {1, 0}, {1, 7}},
		{{^uint64(0), 10}, {0, ^uint64(0)}, {0, 0}, {1, 0}, {1, 7}},
	}
	var rows bytes.Buffer
	observe := func(kind int, indices []int, valueSalt int, nilMap bool) {
		t.Helper()
		universe := ordered[kind]
		mapType := reflect.MapOf(reflect.TypeOf(key(kind, universe[0])), reflect.TypeOf(int(0)))
		value := reflect.Zero(mapType)
		if !nilMap {
			value = reflect.MakeMapWithSize(mapType, len(indices))
		}
		for _, index := range indices {
			value.SetMapIndex(reflect.ValueOf(key(kind, universe[index])), reflect.ValueOf(valueSalt+index))
		}
		got := fmtsort.Sort(value)
		want := slices.Clone(indices)
		slices.Sort(want)
		if got == nil || len(got) != len(want) {
			t.Fatalf("kind %d indices %v: got a nil or wrong-length sort result", kind, indices)
		}
		payloads := make([]string, len(want))
		for pos, index := range want {
			entry := got[pos]
			if entry.Value.Int() != int64(valueSalt+index) || raw(entry.Key) != universe[index] {
				t.Fatalf("kind %d indices %v: wrong pair at slot %d", kind, indices, pos)
			}
			payloads[pos] = strconv.FormatInt(entry.Value.Int(), 10)
		}
		fmt.Fprint(&rows, kind)
		for _, index := range indices {
			w := universe[index]
			fmt.Fprintf(&rows, " %d %d %d", w.a, w.b, valueSalt+index)
		}
		fmt.Fprintf(&rows, "|[%s]\n", strings.Join(payloads, ","))
	}
	if fmtsort.Sort(reflect.ValueOf(42)) != nil {
		t.Fatal("expected a nil result for a non-map value")
	}
	rows.WriteString("-1|nil\n")
	for kind, keys := range ordered {
		all := make([]int, len(keys))
		for i := range all {
			all[i] = len(all) - i - 1
		}
		observe(kind, all, 0, false)
		observe(kind, nil, 0, false)
		observe(kind, nil, 0, true)
	}
	for _, seed := range []int64{17, 103, 2027} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			kind := i % len(ordered)
			indices := random.Perm(len(ordered[kind]))
			indices = indices[:random.Intn(len(indices)+1)]
			observe(kind, indices, random.Intn(10000)-5000, false)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_FMTSORT_SORT_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
