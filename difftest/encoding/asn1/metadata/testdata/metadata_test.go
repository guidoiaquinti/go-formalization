package asn1

import (
	"fmt"
	"math/big"
	"math/rand/v2"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
	"unsafe"
)

type fixtureSET []int
type fixtureByte uint8
type bytesSET []fixtureByte
type fixtureset []int
type genericSET[T any] []T
type rawLookalike RawValue
type oidLookalike ObjectIdentifier
type bitsLookalike BitString
type timeLookalike time.Time
type enumLookalike Enumerated
type bigLookalike big.Int

type typeCheck struct {
	typ      reflect.Type
	special  int
	tag      int
	compound bool
}

func builtinChecks() []typeCheck {
	return []typeCheck{
		{typ: reflect.TypeFor[bool](), tag: 1},
		{typ: reflect.TypeFor[int](), tag: 2},
		{typ: reflect.TypeFor[int8](), tag: 2},
		{typ: reflect.TypeFor[int16](), tag: 2},
		{typ: reflect.TypeFor[int32](), tag: 2},
		{typ: reflect.TypeFor[int64](), tag: 2},
		{typ: reflect.TypeFor[uint]()}, {typ: reflect.TypeFor[uint8]()}, {typ: reflect.TypeFor[uint16]()},
		{typ: reflect.TypeFor[uint32]()}, {typ: reflect.TypeFor[uint64]()}, {typ: reflect.TypeFor[uintptr]()},
		{typ: reflect.TypeFor[float32]()}, {typ: reflect.TypeFor[float64]()},
		{typ: reflect.TypeFor[complex64]()}, {typ: reflect.TypeFor[complex128]()},
		{typ: reflect.TypeFor[[1]byte]()}, {typ: reflect.TypeFor[chan int]()}, {typ: reflect.TypeFor[func()]()},
		{typ: reflect.TypeFor[any]()}, {typ: reflect.TypeFor[map[int]int]()}, {typ: reflect.TypeFor[*int]()},
		{typ: reflect.TypeFor[[]int](), tag: 16, compound: true}, {typ: reflect.TypeFor[string](), tag: 19},
		{typ: reflect.TypeFor[struct{}](), tag: 16, compound: true}, {typ: reflect.TypeFor[unsafe.Pointer]()},
	}
}

func writeMetadataBytes(rows *strings.Builder, value string) {
	for i := range len(value) {
		fmt.Fprintf(rows, " %d", value[i])
	}
}

func compareInvalidRecipient(t *testing.T, rows *strings.Builder, typ reflect.Type) {
	t.Helper()
	want := "asn1: Unmarshal recipient value is nil"
	mode := 0
	var label string
	if typ != nil {
		label = typ.String()
		if typ.Kind() == reflect.Pointer {
			mode = 2
			want += " " + label
		} else {
			mode = 1
			want = "asn1: Unmarshal recipient value is non-pointer " + label
		}
	}
	got := (&invalidUnmarshalError{Type: typ}).Error()
	if got != want {
		t.Fatalf("invalidUnmarshalError(%v)=%q, want %q", typ, got, want)
	}
	fmt.Fprintf(rows, "1 %d", mode)
	writeMetadataBytes(rows, label)
	fmt.Fprintf(rows, "|%x\n", got)
}

func boolFlag(value bool) int {
	if value {
		return 1
	}
	return 0
}

func TestGoLeanASN1Metadata(t *testing.T) {
	var rows strings.Builder
	basics := builtinChecks()
	extra := []typeCheck{
		{reflect.TypeFor[RawValue](), 1, -1, false},
		{reflect.TypeFor[ObjectIdentifier](), 2, 6, false},
		{reflect.TypeFor[BitString](), 3, 3, false},
		{reflect.TypeFor[time.Time](), 4, 23, false},
		{reflect.TypeFor[Enumerated](), 5, 10, false},
		{reflect.TypeFor[*big.Int](), 6, 2, false},
		{typ: reflect.TypeFor[[]byte](), tag: 4},
		{typ: reflect.TypeFor[fixtureSET](), tag: 17, compound: true},
		{typ: reflect.TypeFor[bytesSET](), tag: 4},
		{typ: reflect.TypeFor[fixtureset](), tag: 16, compound: true},
		{typ: reflect.TypeFor[genericSET[int]](), tag: 16, compound: true},
		{typ: reflect.TypeFor[rawLookalike](), tag: 16, compound: true},
		{typ: reflect.TypeFor[oidLookalike](), tag: 16, compound: true},
		{typ: reflect.TypeFor[bitsLookalike](), tag: 16, compound: true},
		{typ: reflect.TypeFor[timeLookalike](), tag: 16, compound: true},
		{typ: reflect.TypeFor[enumLookalike](), tag: 2},
		{typ: reflect.TypeFor[*bigLookalike]()},
		{typ: reflect.TypeFor[Flag](), tag: 1},
		{typ: reflect.TypeFor[RawContent](), tag: 4},
	}
	types := append(basics, extra...)
	compareInvalidRecipient(t, &rows, nil)
	for _, c := range types {
		compareInvalidRecipient(t, &rows, c.typ)
		compareInvalidRecipient(t, &rows, reflect.PointerTo(c.typ))
		match, tag, compound, ok := getUniversalType(c.typ)
		wantMatch, wantOK := c.special == 1, c.tag != 0
		if match != wantMatch || tag != c.tag || compound != c.compound || ok != wantOK {
			t.Fatalf("getUniversalType(%v)=(%t,%d,%t,%t), want (%t,%d,%t,%t)",
				c.typ, match, tag, compound, ok, wantMatch, c.tag, c.compound, wantOK)
		}
		elem := reflect.Invalid
		if c.typ.Kind() == reflect.Slice {
			elem = c.typ.Elem().Kind()
		}
		fmt.Fprintf(&rows, "4 %d %d %d", c.special, c.typ.Kind(), elem)
		writeMetadataBytes(&rows, c.typ.Name())
		fmt.Fprintf(&rows, "|%d %d %d %d\n", boolFlag(match), tag, boolFlag(compound), boolFlag(ok))
	}
	for kind := reflect.Invalid; kind <= reflect.UnsafePointer; kind++ {
		want := kind >= reflect.Int && kind <= reflect.Int64
		got := canHaveDefaultValue(kind)
		if got != want {
			t.Fatalf("canHaveDefaultValue(%v)=%t, want %t", kind, got, want)
		}
		fmt.Fprintf(&rows, "3 %d|%d\n", kind, boolFlag(got))
	}
	for i := range 256 {
		got := isNumeric(byte(i))
		want := strings.ContainsRune("0123456789 ", rune(i))
		if got != want {
			t.Fatalf("isNumeric(%d)=%t, want %t", i, got, want)
		}
		fmt.Fprintf(&rows, "2 %d|%d\n", i, boolFlag(got))
	}
	message := func(msg string) {
		structural := (StructuralError{Msg: msg}).Error()
		syntax := (SyntaxError{Msg: msg}).Error()
		if structural != "asn1: structure error: "+msg || syntax != "asn1: syntax error: "+msg {
			t.Fatalf("format %q returned %q and %q", msg, structural, syntax)
		}
		fmt.Fprint(&rows, 0)
		writeMetadataBytes(&rows, msg)
		fmt.Fprintf(&rows, "|%x %x\n", structural, syntax)
	}
	for _, s := range []string{"", "integer", "a\x00b", "é", "🙂", "field: tag", "multiple\nlines", "trailing whitespace "} {
		message(s)
	}
	alphabet := []rune("0123 abc\v\x00\n:!?é語🙂")
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			var msg strings.Builder
			for range rng.IntN(21) {
				msg.WriteRune(alphabet[rng.IntN(len(alphabet))])
			}
			message(msg.String())
		}
	}
	t.Logf("%d type metadata profiles, %d invalid-recipient profiles, 27 kind profiles, 256 bytes, 51,008 messages", len(types), 1+2*len(types))
	if err := os.WriteFile(os.Getenv("GOLEAN_ASN1_METADATA"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
