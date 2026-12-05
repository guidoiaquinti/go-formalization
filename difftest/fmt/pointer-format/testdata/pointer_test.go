package fmt_test

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"unsafe"
)

func specPointer(address uintptr, name string, verb rune, width, prec, flags int) string {
	var sharpV bool
	if verb == 'v' {
		sharpV = flags&16 != 0
		flags &^= 16 | 32
		if address == 0 && sharpV {
			return "(" + name + ")(nil)"
		}
		if address == 0 {
			text := "<nil>"
			if flags&1 == 0 || width <= len(text) {
				return text
			}
			padding := width - len(text)
			if flags&4 != 0 {
				return text + strings.Repeat(" ", padding)
			}
			if flags&8 != 0 {
				return strings.Repeat("0", padding) + text
			}
			return strings.Repeat(" ", padding) + text
		}
	}
	if verb == 'v' || verb == 'p' {
		verb = 'x'
		flags ^= 16
	}
	format := []byte{'%'}
	for _, flag := range []struct {
		mask int
		text byte
	}{{4, '-'}, {8, '0'}, {16, '#'}, {32, '+'}, {64, ' '}} {
		if flags&flag.mask != 0 {
			format = append(format, flag.text)
		}
	}
	if flags&1 != 0 {
		format = append(format, '*')
	}
	if flags&2 != 0 {
		format = strconv.AppendInt(append(format, '.'), int64(prec), 10)
	}
	format = append(format, string(verb)...)
	args := []any{address}
	if flags&1 != 0 {
		args = []any{width, address}
	}
	text := fmt.Sprintf(string(format), args...)
	if sharpV {
		return "(" + name + ")(" + text + ")"
	}
	return text
}

func TestGoLeanFmtPointer(t *testing.T) {
	file, err := os.OpenFile(os.Getenv("GOLEAN_FMT_POINTER_ROWS"), os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	var n int
	values := [][]any{
		{(*int)(nil), &n},
		{(chan int)(nil), make(chan int)},
		{(func())(nil), func() {}},
		{(map[int]int)(nil), make(map[int]int)},
		{([]int)(nil), []int{1}},
		{unsafe.Pointer(nil), unsafe.Pointer(&n)},
	}
	run := func(kind, which int, verb rune, width, prec, flags int) {
		t.Helper()
		var value any = true
		var address uintptr
		want := ":%!" + string(verb) + "(bool=true)"
		if kind < len(values) {
			value = values[kind][which]
			reflected := reflect.ValueOf(value)
			address = uintptr(reflected.UnsafePointer())
			want = ":" + specPointer(address, reflected.Type().String(), verb, width, prec, flags)
		}
		got := fmt.GoLeanFmtPointer(value, verb, width, prec, flags)
		if got != want {
			t.Fatalf("kind %d, value %d, verb %c, width %d, precision %d, flags %d: Go %q, want %q",
				kind, which, verb, width, prec, flags, got, want)
		}
		if _, err := fmt.Fprintf(out, "%d %d %d %d %d %d|%x\n", address, kind, verb, width, prec, flags, want); err != nil {
			t.Fatal(err)
		}
	}
	verbs := []rune("vpbdoxX")
	for kind := range values {
		for which := range values[kind] {
			for _, verb := range verbs {
				for flags := range 128 {
					for _, dimensions := range [][2]int{{0, 0}, {8, 0}, {20, 6}} {
						run(kind, which, verb, dimensions[0], dimensions[1], flags)
					}
				}
			}
		}
	}
	run(6, 0, 'p', 0, 0, 0)
	run(6, 0, '界', 0, 0, 0)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			run(random.IntN(len(values)), random.IntN(2), verbs[random.IntN(len(verbs))],
				random.IntN(32), random.IntN(24), random.IntN(128))
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
