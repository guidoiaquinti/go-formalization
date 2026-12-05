package asn1

import (
	"bytes"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type fieldPart struct {
	text  string
	apply func(*fieldParameters)
}

func parameterChoices() []fieldPart {
	noChange := func(*fieldParameters) {}
	v1, v2 := 8, 17
	d1, d2 := int64(-128), int64(math.MaxInt64)
	zeroTag := func(p *fieldParameters) {
		if p.tag == nil {
			p.tag = new(int)
		}
	}
	return []fieldPart{
		{"", noChange}, {"unknown", noChange}, {"tag:bad", noChange}, {"default:bad", noChange},
		{"optional", func(p *fieldParameters) { p.optional = true }},
		{"explicit", func(p *fieldParameters) { p.explicit = true; zeroTag(p) }},
		{"application", func(p *fieldParameters) { p.application = true; zeroTag(p) }},
		{"private", func(p *fieldParameters) { p.private = true; zeroTag(p) }},
		{"set", func(p *fieldParameters) { p.set = true }},
		{"omitempty", func(p *fieldParameters) { p.omitEmpty = true }},
		{"tag:+8", func(p *fieldParameters) { p.tag = &v1 }},
		{"tag:17", func(p *fieldParameters) { p.tag = &v2 }},
		{"default:-128", func(p *fieldParameters) { p.defaultValue = &d1 }},
		{"default:9223372036854775807", func(p *fieldParameters) { p.defaultValue = &d2 }},
		{"ia5", func(p *fieldParameters) { p.stringType = TagIA5String }},
		{"printable", func(p *fieldParameters) { p.stringType = TagPrintableString }},
		{"numeric", func(p *fieldParameters) { p.stringType = TagNumericString }},
		{"utf8", func(p *fieldParameters) { p.stringType = TagUTF8String }},
		{"utc", func(p *fieldParameters) { p.timeType = TagUTCTime }},
		{"generalized", func(p *fieldParameters) { p.timeType = TagGeneralizedTime }},
	}
}

func fieldOptional[T int | int64](n *T) string {
	if n == nil {
		return "-"
	}
	return strconv.FormatInt(int64(*n), 10)
}

func fieldFlag(v bool) int {
	if v {
		return 1
	}
	return 0
}

func fieldSummary(p fieldParameters) string {
	return fmt.Sprintf("%d,%d,%d,%d,%s,%s,%d,%d,%d,%d", fieldFlag(p.optional), fieldFlag(p.explicit), fieldFlag(p.application),
		fieldFlag(p.private), fieldOptional(p.defaultValue), fieldOptional(p.tag), p.stringType, p.timeType, fieldFlag(p.set), fieldFlag(p.omitEmpty))
}

func compareFieldParameters(t *testing.T, rows *strings.Builder, parts []fieldPart) {
	t.Helper()
	names := make([]string, len(parts))
	var want fieldParameters
	for i, part := range parts {
		names[i] = part.text
		part.apply(&want)
	}
	input := strings.Join(names, ",")
	got := fieldSummary(parseFieldParameters(input))
	if expected := fieldSummary(want); got != expected {
		t.Fatalf("parseFieldParameters(%q)=%s, want %s", input, got, expected)
	}
	fmt.Fprintf(rows, "0 %d", strconv.IntSize)
	for i := range len(input) {
		fmt.Fprintf(rows, " %d", input[i])
	}
	fmt.Fprintf(rows, "|%s\n", got)
}

var defaultTypes = []reflect.Type{reflect.TypeFor[int](), reflect.TypeFor[int8](), reflect.TypeFor[int16](),
	reflect.TypeFor[int32](), reflect.TypeFor[int64](), reflect.TypeFor[uint](), reflect.TypeFor[bool](), reflect.TypeFor[string]()}

func compareDefault(t *testing.T, rows *strings.Builder, typ reflect.Type, optional, hasDefault bool, fallback int64) {
	t.Helper()
	value := reflect.New(typ).Elem()
	var width int
	const initial int64 = 1
	signed := value.CanInt()
	got := func() int64 {
		switch value.Kind() {
		case reflect.Uint:
			return int64(value.Uint())
		case reflect.Bool:
			return int64(fieldFlag(value.Bool()))
		case reflect.String:
			return int64(len(value.String()))
		default:
			return value.Int()
		}
	}
	switch value.Kind() {
	case reflect.Uint:
		value.SetUint(uint64(initial))
	case reflect.Bool:
		value.SetBool(true)
	case reflect.String:
		value.SetString("a")
	default:
		width = value.Type().Bits()
		value.SetInt(initial)
	}
	p := fieldParameters{optional: optional}
	if hasDefault {
		p.defaultValue = &fallback
	}
	ok := setDefaultValue(value, p)
	want := initial
	if signed && optional && hasDefault {
		switch width {
		case 8:
			want = int64(int8(fallback))
		case 16:
			want = int64(int16(fallback))
		case 32:
			want = int64(int32(fallback))
		case 64:
			want = fallback
		}
	}
	if ok != optional || got() != want {
		t.Fatalf("setDefaultValue(%v,%v)=%d,%t, want %d,%t", typ, p, got(), ok, want, optional)
	}
	fmt.Fprintf(rows, "1 %d %d %d %d %d %d|%d,%d\n", typ.Kind(), width, initial, fieldFlag(optional), fieldFlag(hasDefault), fallback, fieldFlag(ok), got())
}

func compareLength(t *testing.T, rows *strings.Builder, offset, length, limit int) {
	t.Helper()
	got := invalidLength(offset, length, limit)
	want := offset > limit || length > limit-offset
	if got != want {
		t.Fatalf("invalidLength(%d,%d,%d)=%t, want %t", offset, length, limit, got, want)
	}
	fmt.Fprintf(rows, "2 %d %d %d|%d\n", offset, length, limit, fieldFlag(got))
}

func compareStrip(t *testing.T, rows *strings.Builder, tag int, body []byte) {
	t.Helper()
	header := appendTagAndLength(nil, tagAndLength{class: 2, tag: tag, length: len(body)})
	input := append(slices.Clone(header), body...)
	got := stripTagAndLength(input)
	if !bytes.Equal(got, body) || (len(got) > 0 && &got[0] != &input[len(header)]) {
		t.Fatalf("stripTagAndLength(%x)=%x, want aliased %x", input, got, body)
	}
	fmt.Fprint(rows, 3)
	for _, b := range input {
		fmt.Fprintf(rows, " %d", b)
	}
	fmt.Fprintf(rows, "|%x\n", got)
}

func oidOctets(n int) []byte {
	groups := []byte{byte(n % 128)}
	for n /= 128; n != 0; n /= 128 {
		groups = append(groups, 128+byte(n%128))
	}
	slices.Reverse(groups)
	return groups
}

func compareFieldOID(t *testing.T, rows *strings.Builder, arcs []int) {
	t.Helper()
	data := oidOctets(40*arcs[0] + arcs[1])
	for _, arc := range arcs[2:] {
		data = append(data, oidOctets(arc)...)
	}
	got, err := parseObjectIdentifier(data)
	if err != nil || !slices.Equal(got, arcs) {
		t.Fatalf("parseObjectIdentifier(%x)=%v,%v, want %v", data, got, err, arcs)
	}
	fmt.Fprint(rows, 4)
	for _, b := range data {
		fmt.Fprintf(rows, " %d", b)
	}
	fmt.Fprintln(rows, "|"+got.String())
}

func TestGoLeanASN1FieldValues(t *testing.T) {
	var rows strings.Builder
	choices := parameterChoices()
	for _, a := range choices {
		compareFieldParameters(t, &rows, []fieldPart{a})
		for _, b := range choices {
			compareFieldParameters(t, &rows, []fieldPart{a, b})
		}
	}
	for _, ty := range defaultTypes {
		for _, optional := range []bool{false, true} {
			for _, hasDefault := range []bool{false, true} {
				for _, fallback := range []int64{math.MinInt64, -129, -128, -1, 0, 127, 128, 255, 256, math.MaxInt64} {
					compareDefault(t, &rows, ty, optional, hasDefault, fallback)
				}
			}
		}
	}
	for offset := range 5 {
		for length := range 5 {
			for size := range 9 {
				compareLength(t, &rows, offset, length, size)
			}
		}
	}
	for _, tag := range []int{0, 30, 31, 127, 128, 16384} {
		for _, n := range []int{0, 1, 127, 128, 255, 256} {
			compareStrip(t, &rows, tag, bytes.Repeat([]byte{0x55}, n))
		}
	}
	for first := range 3 {
		second := []int{0, 1, 38, 39}
		if first == 2 {
			second = []int{0, 47, 48, 127, 128, math.MaxInt32 - 80}
		}
		for _, b := range second {
			for _, tail := range [][]int{nil, {0}, {127, 128, 16383, 16384, math.MaxInt32}} {
				compareFieldOID(t, &rows, append([]int{first, b}, tail...))
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			parts := make([]fieldPart, rng.IntN(10))
			for i := range parts {
				parts[i] = choices[rng.IntN(len(choices))]
			}
			compareFieldParameters(t, &rows, parts)
			compareDefault(t, &rows, defaultTypes[rng.IntN(len(defaultTypes))], rng.IntN(2) == 1, rng.IntN(2) == 1, int64(rng.Uint64()))
			offset, length := rng.IntN(4097), rng.IntN(4097)
			compareLength(t, &rows, offset, length, max(0, offset+length+rng.IntN(17)-8))
			body := make([]byte, rng.IntN(17))
			for i := range body {
				body[i] = byte(rng.Uint32())
			}
			compareStrip(t, &rows, rng.IntN(2049), body)
			arcs := make([]int, 2+rng.IntN(7))
			arcs[0] = rng.IntN(3)
			arcs[1] = rng.IntN(40)
			if arcs[0] == 2 {
				arcs[1] = rng.IntN(math.MaxInt32 - 79)
			}
			for i := 2; i < len(arcs); i++ {
				arcs[i] = int(rng.Uint32() >> 1)
			}
			compareFieldOID(t, &rows, arcs)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_ASN1_FIELD_VALUES"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
