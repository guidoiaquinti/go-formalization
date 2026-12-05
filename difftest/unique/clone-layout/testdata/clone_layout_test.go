package unique

import (
	"bufio"
	"fmt"
	"internal/abi"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanUniqueCloneLayout(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_UNIQUE_CLONE_LAYOUT_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	type inner struct {
		Small   byte
		Text    string
		Pointer *string
	}
	type shape struct{ record, array *abi.Type }
	var shapes [5][5]shape
	toABI := func(typ reflect.Type) *abi.Type { return abi.TypeOf(reflect.New(typ).Interface()).Elem() }
	for m := range 5 {
		for n := range 5 {
			record := reflect.StructOf([]reflect.StructField{
				{Name: "Small", Type: reflect.TypeFor[byte]()},
				{Name: "Rows", Type: reflect.ArrayOf(m, reflect.TypeFor[inner]())},
				{Name: "Texts", Type: reflect.ArrayOf(n, reflect.TypeFor[string]())},
				{Name: "Ptr", Type: reflect.TypeFor[*string]()},
				{Name: "Any", Type: reflect.TypeFor[any]()},
			})
			shapes[m][n] = shape{toABI(record), toABI(reflect.ArrayOf(n, record))}
		}
	}
	render := func(offsets []uintptr) string {
		fields := make([]string, len(offsets))
		for i, offset := range offsets {
			fields[i] = strconv.FormatUint(uint64(offset), 10)
		}
		return strings.Join(fields, ",")
	}
	scanner := bufio.NewScanner(file)
	for i := 1; scanner.Scan(); i++ {
		input, want, found := strings.Cut(scanner.Text(), "|")
		if !found {
			t.Fatalf("case %d: missing expected state", i)
		}
		var kind, m, n int
		var base, prior uintptr
		if _, err := fmt.Sscan(input, &kind, &m, &n, &base, &prior); err != nil {
			t.Fatal(err)
		}
		pair := shapes[m][n]
		var typ *abi.Type
		switch kind {
		case 1:
			typ = abi.TypeFor[string]()
		case 2:
			typ = pair.record
		case 3:
			typ = pair.array
		case 4:
			typ = abi.TypeFor[*string]()
		}
		made := makeCloneSeq(typ)
		a, b := cloneSeq{stringOffsets: []uintptr{prior}}, cloneSeq{stringOffsets: []uintptr{prior}}
		buildStructCloneSeq(pair.record, &a, base)
		buildArrayCloneSeq(pair.array, &b, base)
		got := strings.Join([]string{render(made.stringOffsets), render(a.stringOffsets), render(b.stringOffsets)}, "|")
		if got != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s", i, input, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
