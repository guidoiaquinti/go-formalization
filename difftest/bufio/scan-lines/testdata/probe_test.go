package bufio

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func showScanSlice(data []byte) string {
	if data == nil {
		return "nil"
	}
	digits := make([]string, len(data))
	for i, b := range data {
		digits[i] = strconv.Itoa(int(b))
	}
	return fmt.Sprintf("%d [%s]", cap(data), strings.Join(digits, ","))
}

func callScanBytes(data []byte, eof bool) (n int, token []byte, err error, bounds bool) {
	defer func() {
		if p := recover(); p != nil {
			if _, ok := p.(runtime.Error); !ok || !strings.Contains(fmt.Sprint(p), "slice bounds out of range") {
				panic(p)
			}
			bounds = true
		}
	}()
	n, token, err = ScanBytes(data, eof)
	return
}

func TestGoLeanScanLines(t *testing.T) {
	dir := os.Getenv("GOLEAN_BUFIO_SCAN_LINES_DIR")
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
		eof, length := number(0) == 1, number(1)
		var data []byte
		if number(2) == 1 {
			backing := make([]byte, len(fields)-3)
			for i := range backing {
				backing[i] = byte(number(i + 3))
			}
			data = backing[:length]
		}
		checkToken := func(token []byte, want string, absent bool) {
			if (token == nil) != absent || string(token) != want {
				t.Fatalf("row %d: token %q nil=%t, want %q nil=%t", i, token, token == nil, want, absent)
			}
			if !absent && (cap(token) != cap(data) || len(token) != 0 && &token[0] != &data[:cap(data)][0]) {
				t.Fatalf("row %d: output does not preserve the slice view", i)
			}
		}
		n, token, err, bounds := callScanBytes(data, eof)
		byteOut := "panic"
		switch {
		case eof && length == 0:
			if n != 0 || err != nil || bounds {
				t.Fatalf("row %d: ScanBytes failed empty EOF", i)
			}
			checkToken(token, "", true)
		case cap(data) == 0:
			if !bounds {
				t.Fatalf("row %d: ScanBytes should panic on an empty non-EOF slice of capacity zero", i)
			}
		default:
			if n != 1 || err != nil || bounds {
				t.Fatalf("row %d: ScanBytes did not return one byte", i)
			}
			checkToken(token, string(data[:1]), false)
		}
		if !bounds {
			byteOut = fmt.Sprintf("%d %s", n, showScanSlice(token))
		}
		n, token, err = ScanLines(data, eof)
		head, _, newline := strings.Cut(string(data), "\n")
		wantAdvance, wantToken, absent := 0, "", true
		if newline {
			wantAdvance, wantToken, absent = len(head)+1, strings.TrimSuffix(head, "\r"), false
		} else if eof && length > 0 {
			wantAdvance, wantToken, absent = length, strings.TrimSuffix(string(data), "\r"), false
		}
		if n != wantAdvance || err != nil {
			t.Fatalf("row %d: ScanLines advance/error = %d/%v, want %d/nil", i, n, err, wantAdvance)
		}
		checkToken(token, wantToken, absent)
		lineOut := fmt.Sprintf("%d %s", n, showScanSlice(token))
		dropped := dropCR(data)
		checkToken(dropped, strings.TrimSuffix(string(data), "\r"), data == nil)
		fmt.Fprintln(&output, strings.Join([]string{byteOut, lineOut, showScanSlice(dropped)}, " | "))
	}
	if err := os.WriteFile(filepath.Join(dir, "output"), []byte(output.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
