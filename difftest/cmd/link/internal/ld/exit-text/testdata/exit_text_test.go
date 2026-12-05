package ld

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func exitTextList[T ~uint8 | ~uint32 | ~int](values []T) string {
	out := make([]string, len(values))
	for i, value := range values {
		out[i] = strconv.FormatUint(uint64(value), 10)
	}
	return "[" + strings.Join(out, ",") + "]"
}

func captureExitText(call func()) (failure any) {
	defer func() { failure = recover() }()
	call()
	return nil
}

func TestGoLeanLinkerExitText(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_LINKER_EXIT_TEXT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	original := atExitFuncs
	defer func() { atExitFuncs = original }()
	add := func(actions []int, text string, size int) {
		t.Helper()
		atExitFuncs = nil
		var trace []int
		for i, action := range actions {
			if action == 3 {
				AtExit(nil)
			} else {
				AtExit(func() {
					trace = append(trace, i)
					if action == 1 {
						AtExit(func() { trace = append(trace, i+100) })
					}
					if action == 2 {
						panic("fixture")
					}
				})
			}
			if len(trace) != 0 || len(atExitFuncs) != i+1 {
				t.Fatal("AtExit executed callback or failed to append")
			}
		}
		registered := len(atExitFuncs)
		run := func() string {
			trace = nil
			panicCode := 0
			switch failure := captureExitText(runAtExitFuncs); failure {
			case nil:
				if atExitFuncs != nil {
					t.Fatal("successful exit callbacks did not clear the slice")
				}
			case "fixture":
				panicCode = 1
			default:
				if _, ok := failure.(runtime.Error); !ok {
					t.Fatalf("unexpected callback panic %v", failure)
				}
				panicCode = 2
			}
			return fmt.Sprintf("%s:%d:%d", exitTextList(trace), len(atExitFuncs), panicCode)
		}
		first, second := run(), run()
		trimmed := artrim([]byte(text))
		if trimmed != strings.Trim(text, " ") {
			t.Fatalf("unexpected trim for %q", text)
		}
		words := make([]uint32, size, size+2)
		for i := range words {
			words[i] = 0xdeadbeef
		}
		panicked := 0
		if failure := captureExitText(func() { stringtouint32(words, text) }); failure != nil {
			if _, ok := failure.(runtime.Error); !ok {
				t.Fatalf("unexpected packing panic %v", failure)
			}
			panicked = 1
		}
		fmt.Fprintf(out, "%d %d", size, len(actions))
		for _, action := range actions {
			fmt.Fprintf(out, " %d", action)
		}
		for _, b := range []byte(text) {
			fmt.Fprintf(out, " %d", b)
		}
		fmt.Fprintf(out, "\t%d|%s|%s|%s|%d:%s\n", registered, first, second, exitTextList([]byte(trimmed)), panicked, exitTextList(words))
	}
	actionSets := [][]int{nil, {0}, {0, 0, 0}, {1, 0}, {0, 2, 1}, {0, 3, 1}, {1, 1}}
	texts := []string{"", " ", "   ", "a", "abcd", "abcde", " ab cd ", "\t text\t ", "\x00\xff", " é "}
	for _, actions := range actionSets {
		for _, text := range texts {
			for size := range 5 {
				add(actions, text, size)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			text := make([]byte, random.IntN(21))
			for i := range text {
				text[i] = byte(random.Uint32())
				if random.IntN(3) == 0 {
					text[i] = ' '
				}
			}
			actions := make([]int, random.IntN(8))
			for i := range actions {
				actions[i] = random.IntN(4)
			}
			add(actions, string(text), random.IntN(8))
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
