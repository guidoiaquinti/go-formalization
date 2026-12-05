package main

import (
	"bytes"
	"fmt"
	"go/types"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const casesEnv = "GOLEAN_DOC_READER_HELPER_CASES"

type testCase struct {
	mode int
	flag int
	text string
}

func (c testCase) want() string {
	switch c.mode {
	case 0:
		words := bytes.FieldsFunc([]byte(c.text), func(r rune) bool {
			return r == ' ' || r == '\r' || r == '\t'
		})
		var output strings.Builder
		output.WriteString("bytes")
		for _, b := range bytes.Join(words, []byte{' '}) {
			fmt.Fprintf(&output, " %d", b)
		}
		return output.String()
	case 1:
		_, builtinType := types.Universe.Lookup(c.text).(*types.TypeName)
		return strconv.FormatBool(builtinType && c.flag != 1)
	case 2:
		first, _ := utf8.DecodeRuneInString(c.text)
		return strconv.FormatBool(c.flag%2 != 0 || unicode.Is(unicode.Lu, first))
	default:
		panic("unknown reader helper case")
	}
}

func cases() []testCase {
	var result []testCase
	alphabet := []byte{' ', '\t', '\r', '\n', 'x', 0xff}
	var addClean func(string, int)
	addClean = func(prefix string, length int) {
		result = append(result, testCase{0, 0, prefix})
		if length > 0 {
			for _, b := range alphabet {
				addClean(prefix+string([]byte{b}), length-1)
			}
		}
	}
	addClean("", 4)
	for _, name := range append(types.Universe.Names(), "", "Int", "unsafe.Pointer", "int\x00", "\xff") {
		for flag := range 4 {
			result = append(result, testCase{1, flag, name})
		}
	}
	for _, name := range []string{"", "\x00", "\xff", "A", "a", "_A", "É", "é", "ǅ", "Σ", "σ", "𐐀", "𐐨", "包", "aZ"} {
		for _, mode := range []int{math.MinInt, -2, -1, 0, 1, 2, 3, 4, math.MaxInt} {
			result = append(result, testCase{2, mode, name})
		}
	}

	names := types.Universe.Names()
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			raw := make([]byte, random.IntN(65))
			for i := range raw {
				raw[i] = byte(random.Uint32())
				if random.IntN(2) == 0 {
					raw[i] = alphabet[random.IntN(len(alphabet))]
				}
			}
			result = append(result, testCase{0, 0, string(raw)})

			name := names[random.IntN(len(names))]
			switch random.IntN(3) {
			case 1:
				name += string(raw)
			case 2:
				name = string(raw)
			}
			result = append(result, testCase{1, random.IntN(4), name})

			name = string(raw)
			if random.IntN(2) == 0 {
				name = string(rune(random.IntN(utf8.MaxRune+1))) + name
			}
			result = append(result, testCase{2, int(random.Uint64()), name})
		}
	}
	return result
}

func compare() error {
	allCases := cases()
	var input, withExpected strings.Builder
	want := make([]string, len(allCases))
	counts := [3]int{}
	for i, c := range allCases {
		fmt.Fprintf(&input, "%d %d", c.mode, c.flag)
		for j := range len(c.text) {
			fmt.Fprintf(&input, " %d", c.text[j])
		}
		input.WriteByte('\n')
		want[i] = c.want()
		fmt.Fprintf(&withExpected, "%d %d x%x\t%s\n", c.mode, c.flag, c.text, want[i])
		counts[c.mode]++
	}
	dir, err := os.MkdirTemp("", "golean-doc-reader-helper-cases-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "cases")
	if err := os.WriteFile(path, []byte(withExpected.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv(casesEnv, path); err != nil {
		return err
	}
	defer os.Unsetenv(casesEnv)
	const fixture = "difftest/go/doc/reader-helpers/testdata/reader_helpers_test.go"
	if err := check.TestInPackage("go/doc", "TestGoLeanReaderHelpers", fixture); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-reader-helpers", len(allCases), strings.NewReader(input.String())) {
		if got != want[i] {
			return fmt.Errorf("case %#v: Lean returned %q, want %q", allCases[i], got, want[i])
		}
	}
	fmt.Printf("go/doc reader helpers: %s (%s/%s), clean %d, isPredeclared %d, isVisible %d (PCG seeds 17, 103, 2027, stream 0)\n",
		runtime.Version(), runtime.GOOS, runtime.GOARCH, counts[0], counts[1], counts[2])
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
