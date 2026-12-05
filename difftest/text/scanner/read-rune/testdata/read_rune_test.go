package scanner

import (
	"bufio"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

var runeReadError = errors.New("injected scanner reader error")

type runeTestReader struct {
	data  []byte
	chunk int
	fail  bool
}

func (r *runeTestReader) Read(p []byte) (int, error) {
	if len(r.data) == 0 {
		if r.fail {
			r.fail = false
			return 0, runeReadError
		}
		return 0, io.EOF
	}
	n := copy(p, r.data[:min(len(r.data), r.chunk)])
	r.data = r.data[n:]
	return n, nil
}

func TestGoLeanScannerReadRune(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_SCANNER_READ_RUNE_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 4096), 256*1024)
	for i := 1; scanner.Scan(); i++ {
		input, want, found := strings.Cut(scanner.Text(), "|")
		if !found {
			t.Fatalf("case %d: missing expected state", i)
		}
		fields := strings.SplitN(input, " ", 5)
		var steps, chunk, fail, token int
		if _, err := fmt.Sscan(input, &steps, &chunk, &fail, &token); err != nil {
			t.Fatal(err)
		}
		data, err := hex.DecodeString(fields[4])
		if err != nil {
			t.Fatal(err)
		}
		reader := &runeTestReader{data: data, chunk: chunk, fail: fail == 1}
		var s Scanner
		s.Init(reader)
		s.tokPos, s.tokEnd = token, 0
		var events []string
		s.Error = func(_ *Scanner, message string) {
			var code int
			switch message {
			case "invalid character NUL":
				code = 1
			case "invalid UTF-8 encoding":
				code = 2
			case runeReadError.Error():
				code = 3
			default:
				t.Fatalf("case %d: unexpected callback %q", i, message)
			}
			events = append(events, strconv.Itoa(code))
		}
		var rows []string
		for range steps {
			r := s.next()
			rows = append(rows, fmt.Sprintf("%d,%d,%d,%d,%d,%d,%d,%d,%d,%d",
				r, s.srcPos, s.srcBufOffset, s.line, s.column, s.lastLineLen, s.lastCharLen, s.tokPos, s.tokEnd, s.srcEnd))
		}
		rows = append(rows, hex.EncodeToString(s.tokBuf.Bytes()), strings.Join(events, ","),
			hex.EncodeToString(s.srcBuf[:s.srcEnd]), hex.EncodeToString(reader.data))
		if got := strings.Join(rows, "|"); got != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s", i, input, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
