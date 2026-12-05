package bufio

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func callScanRunes(data []byte, eof bool) (n int, token []byte, err error, bounds bool) {
	defer func() {
		if p := recover(); p != nil {
			if _, ok := p.(runtime.Error); !ok || !strings.Contains(fmt.Sprint(p), "index out of range") {
				panic(p)
			}
			bounds = true
		}
	}()
	n, token, err = ScanRunes(data, eof)
	return
}

func showUnicodeSplit(n int, token, data []byte) string {
	switch {
	case token == nil:
		return fmt.Sprintf("%d nil", n)
	case len(token) != 0 && &token[0] == &errorRune[0]:
		return fmt.Sprintf("%d replacement", n)
	case len(token) > 0:
		for i := range data {
			if &token[0] == &data[i] {
				return fmt.Sprintf("%d %d %d", n, i, len(token))
			}
		}
	}
	return "unexpected token backing"
}

func TestGoLeanScanUnicode(t *testing.T) {
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if isSpace(r) != unicode.IsSpace(r) {
			t.Fatalf("isSpace(%#U) differs from Unicode White_Space", r)
		}
	}
	dir := os.Getenv("GOLEAN_BUFIO_SCAN_UNICODE_DIR")
	input, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	var output strings.Builder
	for i, row := range strings.Split(strings.TrimSpace(string(input)), "\n") {
		fields := strings.Fields(row)
		number := func(n int) int {
			x, err := strconv.Atoi(fields[n])
			if err != nil {
				t.Fatalf("row %d: %v", i, err)
			}
			return x
		}
		eof, scalar := number(0) == 1, rune(number(1))
		data := make([]byte, len(fields)-2)
		for i := range data {
			data[i] = byte(number(i + 2))
		}
		space := 0
		if isSpace(scalar) {
			space = 1
		}
		if (space == 1) != unicode.IsSpace(scalar) {
			t.Fatalf("row %d: isSpace differs from Unicode White_Space", i)
		}
		n, token, err, bounds := callScanRunes(data, eof)
		runeOut := "panic"
		if !bounds {
			runeOut = showUnicodeSplit(n, token, data)
		}
		if len(data) == 0 && !eof {
			if !bounds {
				t.Fatalf("row %d: direct empty ScanRunes call should panic", i)
			}
		} else {
			want := "0 nil"
			if len(data) != 0 && (eof || utf8.FullRune(data)) {
				decoded, width := utf8.DecodeRune(data)
				if decoded == utf8.RuneError && width == 1 {
					want = "1 replacement"
					if string(token) != string(utf8.RuneError) {
						t.Fatalf("row %d: invalid byte did not encode replacement rune", i)
					}
				} else {
					want = fmt.Sprintf("%d 0 %d", width, width)
				}
			}
			if err != nil || runeOut != want {
				t.Fatalf("row %d: ScanRunes got %q with error %v, want %q", i, runeOut, err, want)
			}
		}
		start := len(data)
		wordOut := ""
		for offset, r := range string(data) {
			if !unicode.IsSpace(r) {
				if start == len(data) {
					start = offset
				}
			} else if start < len(data) {
				wordOut = fmt.Sprintf("%d %d %d", offset+utf8.RuneLen(r), start, offset-start)
				break
			}
		}
		if wordOut == "" {
			if eof && start < len(data) {
				wordOut = fmt.Sprintf("%d %d %d", len(data), start, len(data)-start)
			} else {
				wordOut = fmt.Sprintf("%d nil", start)
			}
		}
		n, token, err = ScanWords(data, eof)
		gotWord := showUnicodeSplit(n, token, data)
		if err != nil || gotWord != wordOut {
			t.Fatalf("row %d: ScanWords got %q with error %v, want %q", i, gotWord, err, wordOut)
		}
		fmt.Fprintf(&output, "%s | %s | %d\n", runeOut, gotWord, space)
	}
	if err := os.WriteFile(filepath.Join(dir, "output"), []byte(output.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
