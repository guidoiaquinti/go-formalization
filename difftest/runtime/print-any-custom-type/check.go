package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var typeNames = [...]string{
	"custom文字列", "customBool", "customInt", "customInt8", "customInt16", "customInt32", "customInt64",
	"customUint", "customUint8", "customUint16", "customUint32", "customUint64", "customUintptr",
	"customFloat32", "customFloat64", "customComplex64", "customComplex128",
}

var intWidths = [...]int{strconv.IntSize, 8, 16, 32, 64}

type fixture struct {
	Slot       int
	A, B       uint64
	Text, Want []byte
}

func writeBytes(out *strings.Builder, value string) {
	for index := range len(value) {
		fmt.Fprintf(out, " %d", value[index])
	}
}

func scalar(f fixture) (tag int, input, rendered string) {
	a, b := f.A, f.B
	switch {
	case f.Slot == 0:
		var encoded strings.Builder
		writeBytes(&encoded, string(f.Text))
		text := strings.ReplaceAll(string(f.Text), "\n", "\n\t")
		return 0, encoded.String(), "(\"" + text + "\")"
	case f.Slot == 1:
		return 1, fmt.Sprintf(" %d", a&1), "(" + strconv.FormatBool(a&1 != 0) + ")"
	case f.Slot <= 6:
		shift := 64 - intWidths[f.Slot-2]
		value := strconv.FormatInt(int64(a<<shift)>>shift, 10)
		return 2, " " + value, "(" + value + ")"
	case f.Slot <= 11:
		shift := 64 - intWidths[f.Slot-7]
		value := strconv.FormatUint((a<<shift)>>shift, 10)
		return 3, " " + value, "(" + value + ")"
	case f.Slot == 12:
		// The compiler lowers the uintptr print argument to runtime.printuint.
		value := strconv.FormatUint(uint64(uintptr(a)), 10)
		return 4, " " + value, "(" + value + ")"
	case f.Slot == 13:
		value := float64(math.Float32frombits(uint32(a)))
		return 5, fmt.Sprintf(" %d", uint32(a)), "(" + strconv.FormatFloat(value, 'g', -1, 32) + ")"
	case f.Slot == 14:
		return 6, fmt.Sprintf(" %d", a), "(" + strconv.FormatFloat(math.Float64frombits(a), 'g', -1, 64) + ")"
	case f.Slot == 15:
		value := complex(math.Float32frombits(uint32(a)), math.Float32frombits(uint32(b)))
		return 7, fmt.Sprintf(" %d %d", uint32(a), uint32(b)), strconv.FormatComplex(complex128(value), 'g', -1, 64)
	default:
		value := complex(math.Float64frombits(a), math.Float64frombits(b))
		return 8, fmt.Sprintf(" %d %d", a, b), strconv.FormatComplex(value, 'g', -1, 128)
	}
}

func run() error {
	file, err := os.CreateTemp("", "golean-runtime-print-any-custom-type-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()

	encoder := json.NewEncoder(file)
	var wire strings.Builder
	var wants []string
	add := func(f fixture) error {
		tag, payload, value := scalar(f)
		name := "runtime_test." + typeNames[f.Slot]
		want := name + value
		f.Want = []byte(want)
		fmt.Fprintf(&wire, "%d %d", tag, len(name))
		writeBytes(&wire, name)
		wire.WriteString(payload)
		wire.WriteByte('\n')
		var rendered strings.Builder
		fmt.Fprint(&rendered, len(want))
		writeBytes(&rendered, want)
		wants = append(wants, rendered.String())
		return encoder.Encode(f)
	}

	for _, value := range []string{"", "\n", "\n\n", "abc\n", "a\tb\r\n", "a\"b\\c", "\xff\x00\n", "日本語🙂", "no newline", " leading "} {
		if err := add(fixture{Text: []byte(value)}); err != nil {
			return err
		}
	}
	for i := uint64(0); i <= 1; i++ {
		if err := add(fixture{Slot: 1, A: i}); err != nil {
			return err
		}
	}
	carriers := [][2]uint64{
		{0, 0}, {1, 1}, {math.MaxUint64, math.MaxUint64}, {1 << 63, 1 << 63}, {math.MaxInt64, 0},
		{0x7ff0000000000000, 0xfff0000000000000}, {0xfff8000000000000, 0x7ff0000000000001},
		{0x7f800000, 0xff800000}, {0xffc00000, 0x7f800001}, {0x3f800001, 0xbf800001},
		{0x80000000, 0x80000000}, {0x000fffffffffffff, 0x0010000000000000},
	}
	for slot := 2; slot < len(typeNames); slot++ {
		for _, pair := range carriers {
			if err := add(fixture{Slot: slot, A: pair[0], B: pair[1]}); err != nil {
				return err
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			f := fixture{Slot: rng.IntN(len(typeNames)), A: rng.Uint64(), B: rng.Uint64()}
			if f.Slot == 0 {
				f.Text = make([]byte, rng.IntN(25))
				for i := range f.Text {
					if rng.IntN(4) == 0 {
						f.Text[i] = '\n'
					} else {
						f.Text[i] = byte(rng.Uint64())
					}
				}
			}
			if err := add(f); err != nil {
				return err
			}
		}
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_RUNTIME_PRINT_ANY_CUSTOM_TYPE", file.Name()); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_RUNTIME_PRINT_ANY_CUSTOM_TYPE")
	const dir = "difftest/runtime/print-any-custom-type/testdata/"
	if err := check.TestInPackage("runtime", "TestGoLeanPrintAnyCustomType", dir+"print_any_custom_type_test.go", dir+"capture_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-runtime-print-any-custom-type", len(wants), strings.NewReader(wire.String())) {
		if got != wants[i] {
			return fmt.Errorf("case %d: Lean emitted %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d named scalar diagnostics.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
