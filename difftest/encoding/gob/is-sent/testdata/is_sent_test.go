package gob

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"reflect"
	"strconv"
	"testing"
	"unicode"
	"unicode/utf8"
	"unsafe"
)

func TestGoLeanGobIsSent(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_GOB_IS_SENT_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	rows := bufio.NewWriter(file)
	record := func(field *reflect.StructField, base, depth int, want string) {
		t.Helper()
		got := func() (outcome string) {
			defer func() {
				if recover() != nil {
					outcome = "panic"
				}
			}()
			return strconv.FormatBool(isSent(field))
		}()
		if got != want {
			t.Fatalf("field=%#v base=%d depth=%d: isSent = %s, want %s", field, base, depth, got, want)
		}
		if field == nil {
			fmt.Fprintf(rows, "-2|%s\n", got)
			return
		}
		fmt.Fprintf(rows, "%d %d", base, depth)
		for i := range len(field.Name) {
			fmt.Fprintf(rows, " %d", field.Name[i])
		}
		fmt.Fprintf(rows, "|%s\n", got)
	}
	type namedChan chan int
	type namedFunc func()
	type namedPointer *namedChan
	bases := []reflect.Type{
		reflect.TypeFor[namedChan](), reflect.TypeFor[namedFunc](),
		reflect.TypeFor[bool](), reflect.TypeFor[int](), reflect.TypeFor[int8](),
		reflect.TypeFor[int16](), reflect.TypeFor[int32](), reflect.TypeFor[int64](),
		reflect.TypeFor[uint](), reflect.TypeFor[uint8](), reflect.TypeFor[uint16](),
		reflect.TypeFor[uint32](), reflect.TypeFor[uint64](), reflect.TypeFor[uintptr](),
		reflect.TypeFor[float32](), reflect.TypeFor[float64](), reflect.TypeFor[complex64](),
		reflect.TypeFor[complex128](), reflect.TypeFor[[1]chan int](), reflect.TypeFor[any](),
		reflect.TypeFor[map[int]func()](), reflect.TypeFor[[]chan int](),
		reflect.TypeFor[string](), reflect.TypeFor[struct{ C chan int }](), reflect.TypeFor[unsafe.Pointer](),
	}
	depths := []int{0, 1, 2, 3, 5, 8, 16, 32}
	types := make([][]reflect.Type, len(bases))
	for i, base := range bases {
		types[i] = make([]reflect.Type, depths[len(depths)-1]+1)
		types[i][0] = base
		for d := 1; d < len(types[i]); d++ {
			types[i][d] = reflect.PointerTo(types[i][d-1])
		}
	}
	names := []string{"", "A", "B\xff", "aA", "_Field", "Éx", "éX", "ǅA", "𐐀x", "中A", "\xffA", "\x00A"}
	check := func(name string, i, depth int) {
		r, _ := utf8.DecodeRuneInString(name)
		category := min(i, 2)
		want := unicode.Is(unicode.Lu, r) && i >= 2
		record(&reflect.StructField{Name: name, Type: types[i][depth]}, category, depth, strconv.FormatBool(want))
	}
	for _, name := range names {
		r, _ := utf8.DecodeRuneInString(name)
		want := "false"
		if unicode.Is(unicode.Lu, r) {
			want = "panic"
		}
		record(&reflect.StructField{Name: name}, -1, 0, want)
		for i := range bases {
			for _, depth := range depths {
				check(name, i, depth)
			}
		}
	}
	record(nil, -2, 0, "panic")
	record(&reflect.StructField{Name: "Named", Type: reflect.TypeFor[namedPointer]()}, 0, 1, "false")
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			suffix := string([]byte{byte(random.Uint64()), byte(random.Uint64())})
			prefix := names[random.IntN(len(names))]
			if j%2 != 0 {
				prefix = string(rune(random.IntN(utf8.MaxRune + 1)))
			}
			check(prefix+suffix, random.IntN(len(bases)), random.IntN(len(types[0])))
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
