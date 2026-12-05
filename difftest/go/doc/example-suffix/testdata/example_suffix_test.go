package doc

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func lowerExampleStart(text string) bool {
	first, _ := utf8.DecodeRuneInString(text)
	return text != "" && unicode.Is(unicode.Lower, first)
}

func captureExampleSplit(text string, index int) (prefix, suffix string, accepted, panicked bool) {
	defer func() { panicked = recover() != nil }()
	prefix, suffix, accepted = splitExampleName(text, index)
	return
}

func encodeExampleBytes(text string) string {
	list := make([]string, len(text))
	for i := 0; i < len(text); i++ {
		list[i] = strconv.Itoa(int(text[i]))
	}
	return strings.Join(list, ",")
}

func TestGoLeanExampleSuffix(t *testing.T) {
	var rows strings.Builder
	check := func(label, text string, index int) {
		t.Helper()
		expectedLower := lowerExampleStart(text)
		gotLower := isExampleSuffix(text)
		if gotLower != expectedLower {
			t.Fatalf("%s: isExampleSuffix(%q) = %t, want %t", label, text, gotLower, expectedLower)
		}
		var expectedPrefix, expectedSuffix string
		var expectedAccepted, expectedPanic bool
		switch {
		case index == len(text):
			expectedPrefix, expectedAccepted = text, true
		case index == len(text)-1:
		case index < 0 || index > len(text):
			expectedPanic = true
		default:
			expectedPrefix, expectedSuffix = text[:index], text[index+1:]
			expectedAccepted = lowerExampleStart(expectedSuffix)
		}
		prefix, suffix, accepted, panicked := captureExampleSplit(text, index)
		if panicked != expectedPanic || (!panicked && (prefix != expectedPrefix || suffix != expectedSuffix || accepted != expectedAccepted)) {
			t.Fatalf("%s: splitExampleName(%q, %d) = (%q, %q, %t, panic %t), want (%q, %q, %t, panic %t)",
				label, text, index, prefix, suffix, accepted, panicked, expectedPrefix, expectedSuffix, expectedAccepted, expectedPanic)
		}
		fmt.Fprint(&rows, index)
		for i := 0; i < len(text); i++ {
			fmt.Fprintf(&rows, " %d", text[i])
		}
		fmt.Fprintf(&rows, "~%t ", expectedLower)
		if expectedPanic {
			fmt.Fprintln(&rows, "panic")
		} else {
			fmt.Fprintf(&rows, "%s:%s:%t\n", encodeExampleBytes(expectedPrefix), encodeExampleBytes(expectedSuffix), expectedAccepted)
		}
	}
	fixed := []string{"", "A_a", "A_É", "A_é", "ǅ", "é_tail", "𝔞", "\xe2\x82", "\xef\xbf\xbd", "\x00a"}
	for i := range 256 {
		fixed = append(fixed, string([]byte{byte(i)}))
	}
	for i, text := range fixed {
		for _, j := range []int{math.MinInt, -1, 0, len(text) - 1, len(text), len(text) + 1, math.MaxInt} {
			check(fmt.Sprintf("fixed %d", i), text, j)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for trial := range 17000 {
			randomBytes := make([]byte, random.IntN(24))
			for j := range randomBytes {
				randomBytes[j] = byte(random.Uint32())
			}
			text := string(randomBytes)
			if trial%2 == 0 {
				text = string(rune(random.IntN(utf8.MaxRune+1))) + text
			}
			index := random.IntN(len(text)+5) - 2
			check(fmt.Sprintf("seed %d trial %d", seed, trial), text, index)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_DOC_EXAMPLE_SUFFIX_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
