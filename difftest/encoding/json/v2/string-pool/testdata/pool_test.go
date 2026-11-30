package json

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"testing"
	"unsafe"
)

func TestGoLeanStringPool(t *testing.T) {
	oldPool := stringsPools
	defer func() { stringsPools = oldPool }()
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	stringsPools = &sync.Pool{New: func() any { return new(stringSlice) }}
	f, err := os.Open(os.Getenv("GOLEAN_JSONV2_STRING_POOL"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	receipt := func(s stringSlice) string {
		var parts []string
		for i, v := range s[:cap(s)] {
			if v != "" {
				parts = append(parts, strconv.Itoa(i)+":"+v)
			}
		}
		return fmt.Sprintf("%t:%d:%d:%s", s == nil, len(s), cap(s), strings.Join(parts, ","))
	}
	for n := 0; ; n++ {
		var r struct {
			Cap, Len, Need, Cold, Nil, Tag int
			Want                           string
		}
		if err := dec.Decode(&r); err == io.EOF && n == 60420 {
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", n, err)
		}
		original := func() *stringSlice {
			s := new(stringSlice)
			if r.Nil == 0 {
				a := make(stringSlice, r.Cap)
				for i := range a {
					if (i+r.Tag)%5 == 0 {
						a[i] = strconv.Itoa(i%17 + 1)
					}
				}
				*s = a[:r.Len]
			}
			return s
		}
		getInput := original()
		if r.Cold == 0 {
			stringsPools.Put(getInput)
		}
		oldGet := unsafe.SliceData(*getInput)
		get := getStrings(r.Need)
		if get == nil || r.Cold == 0 && get != getInput {
			t.Fatalf("row %d: wrong pool holder", n)
		}
		if r.Cold == 0 && (unsafe.SliceData(*get) == oldGet) != (r.Need <= r.Cap) {
			t.Fatalf("row %d: wrong backing reuse", n)
		}
		getReceipt := receipt(*get)
		put := original()
		oldPut := *put
		oldPutReceipt := receipt(oldPut)
		putStrings(put)
		if got := stringsPools.Get(); got != put {
			t.Fatalf("row %d: wrong holder after put", n)
		}
		if r.Cap > 1024 && receipt(oldPut) != oldPutReceipt {
			t.Fatalf("row %d: discarded backing was mutated", n)
		}
		got := getReceipt + "|" + receipt(*put)
		if got != r.Want {
			t.Fatalf("row %d: Go %q, Lean %q", n, got, r.Want)
		}
	}
}
