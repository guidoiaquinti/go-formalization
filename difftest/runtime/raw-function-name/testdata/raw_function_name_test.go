package runtime_test

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func rawNamePlain()          {}
func rawNameÉ()              {}
func rawNameGeneric[T any]() {}

type RawNameRecord[T any] struct{ Value T }

func (RawNameRecord[T]) Method()   {}
func (*RawNameRecord[T]) Pointer() {}

func TestGoLeanRawFunctionName(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_RUNTIME_RAW_FUNCTION_NAME"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	add := func(pc uintptr, zero, inModule bool, rawPrefix string) {
		t.Helper()
		valid, offset, table, got := runtime.GoLeanRawName(pc, zero)
		if valid != inModule {
			t.Fatalf("valid descriptor = %t, want %t", valid, inModule)
		}
		want := ""
		if inModule && !zero {
			if offset == 0 {
				t.Fatal("wanted a nonzero name offset for genuine function")
			}
			var terminated bool
			want, _, terminated = strings.Cut(table[offset:], "\x00")
			if !terminated || !strings.HasPrefix(want, rawPrefix) {
				t.Fatalf("unexpected raw name %q for prefix %q", want, rawPrefix)
			}
		} else if offset != 0 {
			t.Fatal("wanted the reserved zero name offset")
		}
		if got != want {
			t.Fatalf("runtime funcname = %q, want %q", got, want)
		}
		flag := 0
		if valid {
			flag = 1
		}
		fmt.Fprintf(rows, "%d %d", flag, offset)
		for i := range len(table) {
			fmt.Fprintf(rows, " %d", table[i])
		}
		digits := make([]string, len(got))
		for i := range len(got) {
			digits[i] = strconv.Itoa(int(got[i]))
		}
		fmt.Fprintf(rows, "|name:%s\n", strings.Join(digits, ","))
	}
	for _, witness := range []struct {
		fn     any
		prefix string
	}{
		{rawNamePlain, "runtime_test.rawNamePlain"},
		{rawNameÉ, "runtime_test.rawNameÉ"},
		{rawNameGeneric[int], "runtime_test.rawNameGeneric["},
		{RawNameRecord[int].Method, "runtime_test.RawNameRecord["},
		{(*RawNameRecord[int]).Pointer, "runtime_test.(*RawNameRecord["},
		{RawNameRecord[int]{}.Method, "runtime_test.RawNameRecord["},
		{runtime.NumGoroutine, "runtime."},
	} {
		pc := reflect.ValueOf(witness.fn).Pointer()
		add(pc, false, true, witness.prefix)
		add(pc, true, true, "")
	}
	add(0, false, false, "")
	add(0, true, false, "")
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
