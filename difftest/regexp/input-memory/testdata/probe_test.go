package regexp

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

func observeInputMemory(f func() string) (output string) {
	defer func() {
		if p := recover(); p != nil {
			if _, ok := p.(runtime.Error); !ok || !strings.Contains(fmt.Sprint(p), "slice bounds out of range") {
				panic(p)
			}
			output = "panic"
		}
	}()
	return f()
}

func inputMemoryFlag(b bool) int {
	if b {
		return 1
	}
	return 0
}

func TestGoLeanRegexpInputMemory(t *testing.T) {
	dir := os.Getenv("GOLEAN_REGEXP_INPUT_MEMORY_DIR")
	fixtures, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	var output strings.Builder
	for i, row := range strings.Split(strings.TrimSpace(string(fixtures)), "\n") {
		fields := strings.Fields(row)
		number := func(n int) int {
			x, err := strconv.Atoi(fields[n])
			if err != nil {
				t.Fatalf("row %d: %v", i, err)
			}
			return x
		}
		position, length, byteLen := number(0), number(1), number(2)
		data := make([]byte, len(fields)-3)
		for i := range data {
			data[i] = byte(number(i + 3))
		}
		body, byteKey, stringKey := data[:length], data[length:length+byteLen], data[length+byteLen:]
		key := &Regexp{prefix: string(stringKey), prefixBytes: byteKey}
		byteInput, stringInput := &inputBytes{str: body}, &inputString{str: string(body)}
		prefixSpec := func(k []byte) bool {
			return len(k) <= len(body) && string(body[:len(k)]) == string(k)
		}
		indexSpec := func(k []byte) string {
			if position < 0 || position > len(body) {
				return "panic"
			}
			for at := position; at+len(k) <= len(body); at++ {
				if string(body[at:at+len(k)]) == string(k) {
					return strconv.Itoa(at - position)
				}
			}
			return "-1"
		}
		stepSpec := "-1 0"
		if position < 0 {
			stepSpec = "panic"
		} else if position < len(body) {
			r, w := utf8.DecodeRune(body[position:])
			stepSpec = fmt.Sprintf("%d %d", r, w)
		}
		before, after := rune(-1), rune(-1)
		if position > 0 && position <= len(body) {
			before, _ = utf8.DecodeLastRune(body[:position])
		}
		if position >= 0 && position < len(body) {
			after, _ = utf8.DecodeRune(body[position:])
		}
		contextSpec := uint64(uint32(before))<<32 | uint64(uint32(after))
		makeRow := func(impl input, k []byte) string {
			allowed := impl.canCheckPrefix()
			prefix := impl.hasPrefix(key)
			index := observeInputMemory(func() string { return strconv.Itoa(impl.index(key, position)) })
			step := observeInputMemory(func() string {
				r, w := impl.step(position)
				return fmt.Sprintf("%d %d", r, w)
			})
			ctx := uint64(impl.context(position))
			if !allowed || prefix != prefixSpec(k) || index != indexSpec(k) || step != stepSpec || ctx != contextSpec {
				t.Fatalf("row %d %T: unexpected prefix, index, step or context", i, impl)
			}
			return fmt.Sprintf("%d %d %d %s %s", inputMemoryFlag(allowed), ctx, inputMemoryFlag(prefix), index, step)
		}
		fmt.Fprintf(&output, "%s | %s\n", makeRow(byteInput, byteKey), makeRow(stringInput, stringKey))
	}
	if err := os.WriteFile(filepath.Join(dir, "output"), []byte(output.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
