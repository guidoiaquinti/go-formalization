package reflect_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

type leanCvtInputText string
type leanCvtOutputRune int32
type leanCvtOutputRunes []rune
type leanCvtOutputNamedRunes []leanCvtOutputRune

func TestGoLeanCvtStringRunes(t *testing.T) {
	sources := []reflect.Type{reflect.TypeFor[string](), reflect.TypeFor[leanCvtInputText]()}
	targets := []reflect.Type{reflect.TypeFor[[]rune](), reflect.TypeFor[leanCvtOutputRunes](),
		reflect.TypeFor[[]leanCvtOutputRune](), reflect.TypeFor[leanCvtOutputNamedRunes]()}
	texts := []string{
		"", "plain", "Aé節🙂", "\x00A", "e\u0301", "é", "🙂", "\xc0\x80",
		"\xe2\x82", "\xf0\x9f\x99", "\xed\xa0\x80", "\xf4\x90\x80\x80",
		"\x80A\xffB", "�\xff", "\xf4\x8f\xbf\xbf", strings.Repeat("aé🙂", 40),
	}
	for value := range 256 {
		texts = append(texts, string([]byte{byte(value)}))
	}
	var rows strings.Builder
	record := func(text string, source, mode, target int) {
		t.Helper()
		value := reflect.ValueOf(text).Convert(sources[source])
		switch mode {
		case 1:
			addressable := reflect.New(sources[source]).Elem()
			addressable.Set(value)
			value = addressable
		case 2:
			value = reflect.ValueOf(&struct{ hidden string }{text}).Elem().Field(0)
		case 3:
			value = reflect.ValueOf(&struct{ leanCvtInputText }{leanCvtInputText(text)}).Elem().Field(0)
		}
		result, normalized := reflect.GoLeanCvtStringRunes(value, targets[target])
		readOnly := mode >= 2
		if result.Type() != targets[target] || result.Kind() != reflect.Slice || result.IsNil() ||
			result.CanInterface() == readOnly || result.CanAddr() || result.CanSet() || !normalized {
			t.Fatalf("source=%d mode=%d target=%d: type=%v, CanInterface=%t, CanAddr=%t",
				source, mode, target, result.Type(), result.CanInterface(), result.CanAddr())
		}
		var expected []rune
		for rest := text; len(rest) > 0; {
			r, size := utf8.DecodeRuneInString(rest)
			expected = append(expected, r)
			rest = rest[size:]
		}
		if result.Len() != len(expected) {
			t.Fatalf("input %q: got %d runes, want %d", text, result.Len(), len(expected))
		}
		for index, want := range expected {
			if got := result.Index(index).Int(); got != int64(want) {
				t.Fatalf("input %q: rune %d got %#x, want %#x", text, index, got, want)
			}
		}

		ro := 0
		if readOnly {
			ro = 1
		}
		fmt.Fprintf(&rows, "%d %d", target, ro)
		for index := range len(text) {
			fmt.Fprint(&rows, " ", text[index])
		}
		fmt.Fprintf(&rows, "|%d %d 0 0", target, ro)
		for index := range result.Len() {
			fmt.Fprint(&rows, " ", result.Index(index).Int())
		}
		fmt.Fprintln(&rows)

		if !readOnly && len(expected) > 0 {
			again, _ := reflect.GoLeanCvtStringRunes(value, targets[target])
			result.Index(0).SetInt(-1)
			if again.Index(0).Int() != int64(expected[0]) || value.String() != text {
				t.Fatal("writing one result changed another conversion or the source string")
			}
		}
	}
	for _, text := range texts {
		for mode := range 4 {
			for source := range sources {
				if mode >= 2 && source != 0 {
					continue
				}
				for target := range targets {
					record(text, source, mode, target)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for profile := range 17000 {
			var bytes []byte
			for range random.IntN(10) {
				switch profile % 3 {
				case 0:
					bytes = append(bytes, byte(random.Uint32()))
				case 1:
					bytes = utf8.AppendRune(bytes, rune(random.Int32N(0x110000)))
				case 2:
					bytes = append(bytes, 'A', 0xff)
					bytes = utf8.AppendRune(bytes, rune(0x10000+random.Int32N(0x100000)))
				}
			}
			record(string(bytes), random.IntN(len(sources)), random.IntN(4), random.IntN(len(targets)))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_CVT_STRING_RUNES"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
