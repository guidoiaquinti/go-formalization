package reflect_test

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

type leanCvtRune int32
type leanCvtNamedRunes []rune
type leanCvtNamedRuneSlice []leanCvtRune
type leanCvtRuneText string
type leanCvtOtherRuneText string

func TestGoLeanCvtRunesString(t *testing.T) {
	sources := []reflect.Type{reflect.TypeFor[[]rune](), reflect.TypeFor[leanCvtNamedRunes](),
		reflect.TypeFor[[]leanCvtRune](), reflect.TypeFor[leanCvtNamedRuneSlice]()}
	targets := []reflect.Type{reflect.TypeFor[string](), reflect.TypeFor[leanCvtRuneText](),
		reflect.TypeFor[leanCvtOtherRuneText]()}
	payloads := [][]rune{nil, {}, []rune("Aé節🙂"), {'e', 0x301, 0, 'z', -1, 0xd800}}
	for _, boundary := range []rune{
		math.MinInt32, -2, -1, 0, 1, 0x7e, 0x7f, 0x80, 0x81, 0x7fe, 0x7ff, 0x800,
		0xd7ff, 0xd800, 0xdbff, 0xdc00, 0xdfff, 0xe000, 0xfffd, 0xffff, 0x10000,
		0x10001, 0x10fffe, 0x10ffff, 0x110000, math.MaxInt32,
	} {
		payloads = append(payloads, []rune{boundary}, []rune{'A', boundary, 'Z'})
	}

	var rows strings.Builder
	record := func(payload []rune, source, mode, target int) {
		t.Helper()
		base := reflect.Zero(sources[source])
		if payload != nil {
			base = reflect.MakeSlice(sources[source], len(payload), len(payload))
			for i, value := range payload {
				base.Index(i).SetInt(int64(value))
			}
		}
		value := base
		switch mode {
		case 1:
			value = reflect.New(base.Type()).Elem()
			value.Set(base)
		case 2:
			copyRunes := slices.Clone(payload)
			base = reflect.ValueOf(copyRunes)
			value = reflect.ValueOf(&struct{ hidden []rune }{copyRunes}).Elem().Field(0)
		case 3:
			copyRunes := leanCvtNamedRunes(slices.Clone(payload))
			base = reflect.ValueOf(copyRunes)
			value = reflect.ValueOf(&struct{ leanCvtNamedRunes }{copyRunes}).Elem().Field(0)
		}
		result, normalized := reflect.GoLeanCvtRunesString(value, targets[target])
		var want []byte
		for _, r := range payload {
			want = utf8.AppendRune(want, r)
		}
		readOnly := mode >= 2
		got := result.String()
		if got != string(want) || result.Type() != targets[target] || result.Kind() != reflect.String ||
			result.CanInterface() == readOnly || result.CanAddr() || result.CanSet() || !normalized {
			t.Fatalf("source=%d mode=%d target=%d: got %q with type=%v, CanInterface=%t, CanAddr=%t",
				source, mode, target, got, result.Type(), result.CanInterface(), result.CanAddr())
		}
		for i, r := range payload {
			base.Index(i).SetInt(int64(r ^ 0x7f))
		}
		if result.String() != string(want) {
			t.Fatalf("source=%d mode=%d: string changed after mutating the source backing slice", source, mode)
		}

		ro, nilSlice := 0, 0
		if readOnly {
			ro = 1
		}
		if payload == nil {
			nilSlice = 1
		}
		fmt.Fprintf(&rows, "%d %d %d", target, ro, nilSlice)
		for _, r := range payload {
			fmt.Fprint(&rows, " ", r)
		}
		fmt.Fprintf(&rows, "|%d %d 0", target, ro)
		for index := range len(got) {
			fmt.Fprint(&rows, " ", got[index])
		}
		fmt.Fprintln(&rows)
	}
	for _, payload := range payloads {
		for mode := range 4 {
			for source := range sources {
				if mode >= 2 && source != 0 {
					continue
				}
				for target := range targets {
					record(payload, source, mode, target)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for profile := range 17000 {
			payload := make([]rune, random.IntN(10))
			for i := range payload {
				switch (profile + i) % 4 {
				case 0:
					payload[i] = rune(random.Uint32())
				case 1:
					payload[i] = rune(random.Int32N(0x110001))
				case 2:
					payload[i] = 0xd7ff + rune(random.IntN(2050))
				case 3:
					payload[i] = rune(random.IntN(256))
				}
			}
			record(payload, random.IntN(len(sources)), random.IntN(4), random.IntN(len(targets)))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_CVT_RUNES_STRING"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
