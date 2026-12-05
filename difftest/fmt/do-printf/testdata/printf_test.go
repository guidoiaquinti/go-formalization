package fmt_test

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

var errPrintfWriter = errors.New("scripted formatted-write error")

type printfWriter struct {
	mode  int
	calls int
	text  string
}

func (w *printfWriter) Write(data []byte) (int, error) {
	w.calls++
	w.text += string(data)
	switch w.mode {
	case 0:
		return len(data), nil
	case 1:
		return len(data) / 2, errPrintfWriter
	case 2:
		return len(data) / 2, nil
	default:
		return 0, errPrintfWriter
	}
}

func capturePrintfStdout(file *os.File, format string, args []any) (int, error) {
	previous := os.Stdout
	os.Stdout = file
	defer func() { os.Stdout = previous }()
	return fmt.Printf(format, args...)
}

func TestGoLeanFmtDoPrintf(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_DO_PRINTF_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	dir := t.TempDir()
	stdout, err := os.Create(filepath.Join(dir, "stdout"))
	if err != nil {
		t.Fatal(err)
	}
	defer stdout.Close()
	closed, err := os.Create(filepath.Join(dir, "closed"))
	if err != nil {
		t.Fatal(err)
	}
	if err := closed.Close(); err != nil {
		t.Fatal(err)
	}
	var offset int64
	scanner := bufio.NewScanner(file)
	for i := 1; scanner.Scan(); i++ {
		input, output, found := strings.Cut(scanner.Text(), "|")
		if !found {
			t.Fatalf("case %d: missing Lean output", i)
		}
		fields := strings.Fields(input)
		length, err := strconv.Atoi(fields[0])
		if err != nil {
			t.Fatal(err)
		}
		format := make([]byte, length)
		for j := range format {
			b, err := strconv.ParseUint(fields[1+j], 10, 8)
			if err != nil {
				t.Fatal(err)
			}
			format[j] = byte(b)
		}
		var args []any
		for _, field := range fields[1+length:] {
			n, err := strconv.Atoi(field)
			if err != nil {
				t.Fatal(err)
			}
			if n == 100 {
				args = append(args, "é\xff")
			} else {
				args = append(args, n)
			}
		}
		text, reordered, wrapped := fmt.GoLeanFmtDoPrintf(string(format), args)
		want := ":" + fmt.Sprintf(string(format), args...)
		if text != want {
			t.Fatalf("case %d (%q %v): direct Go %q, public %q", i, format, args, text, want)
		}
		snapshot := fmt.Sprintf("%x,%t", text, reordered)
		for _, index := range wrapped {
			snapshot += "," + strconv.Itoa(index)
		}
		formatString := string(format)
		rows := []string{snapshot, fmt.Sprintf("%x", fmt.Sprintf(formatString, args...)),
			fmt.Sprintf("%x", fmt.Appendf([]byte{255, 0}, formatString, args...))}
		for mode := range 4 {
			writer := &printfWriter{mode: mode}
			n, err := fmt.Fprintf(writer, formatString, args...)
			status := 0
			if err == errPrintfWriter {
				status = 1
			} else if err != nil {
				t.Fatalf("case %d: unexpected Fprintf error %v", i, err)
			}
			rows = append(rows, fmt.Sprintf("%x,%d,%d,%d", writer.text, n, status, writer.calls))
		}
		n, err := capturePrintfStdout(stdout, formatString, args)
		if err != nil {
			t.Fatalf("case %d: unexpected stdout error %v", i, err)
		}
		end, err := stdout.Seek(0, io.SeekCurrent)
		if err != nil || end < offset {
			t.Fatalf("case %d: invalid stdout offset %d: %v", i, end, err)
		}
		content := make([]byte, end-offset)
		if len(content) > 0 {
			if _, err := stdout.ReadAt(content, offset); err != nil {
				t.Fatal(err)
			}
		}
		offset = end
		rows = append(rows, fmt.Sprintf("%x,%d,0", content, n))
		n, err = capturePrintfStdout(closed, formatString, args)
		if !errors.Is(err, os.ErrClosed) {
			t.Fatalf("case %d: closed stdout returned (%d, %v)", i, n, err)
		}
		rows = append(rows, fmt.Sprintf(",%d,1", n))
		if got := strings.Join(rows, "|"); got != output {
			t.Fatalf("case %d (%q %v): Go %s, Lean %s", i, format, args, got, output)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
