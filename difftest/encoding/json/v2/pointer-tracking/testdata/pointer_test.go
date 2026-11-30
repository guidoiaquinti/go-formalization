package json

import (
	"bufio"
	"encoding/gob"
	"encoding/json/internal"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
)

type goLeanTrackedPointer *int
type goLeanTrackedSlice []int

func TestGoLeanPointerTracking(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_JSON_POINTER_TRACKING"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	a, b := new(int), new(int)
	values := make([]int, 6)
	types := []any{
		a, a, b, goLeanTrackedPointer(a), (*int)(nil), goLeanTrackedPointer(nil),
		values[:2:3], values[:2:5], values[:3], values[1:3], goLeanTrackedSlice(values[:2]), []int(nil),
		map[int]int{}, map[int]int{},
	}
	for i := 0; ; i++ {
		var r struct {
			Mode, A, B, C int
			Want          string
		}
		if err := dec.Decode(&r); err == io.EOF && i == 10976 {
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		var seen seenPointers
		if r.Mode%2 == 1 {
			seen = make(seenPointers)
		}
		state := func() string { return fmt.Sprintf("%t:%d", seen == nil, len(seen)) }
		visit := func(index int) string {
			err := visitPointer(&seen, reflect.ValueOf(types[index]))
			if err != nil && err != internal.ErrCycle {
				t.Fatalf("row %d: wrong cycle error %v", i, err)
			}
			return fmt.Sprintf("%t:%s", err != nil, state())
		}
		leave := func(index int) string {
			leavePointer(&seen, reflect.ValueOf(types[index]))
			return state()
		}
		if r.Mode/2 != 0 {
			leave(r.C)
		}
		got := strings.Join([]string{state(), visit(r.A), visit(r.B), leave(r.C), visit(r.A), leave(r.A), visit(r.B)}, "|")
		if got != r.Want {
			t.Fatalf("row %d: Go %q, Lean %q", i, got, r.Want)
		}
	}
}
