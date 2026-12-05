package fmt_test

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func scanfSnapshot(count, mode int, fn func([]any) (int, error)) string {
	args := make([]any, count)
	for i := range args {
		if (i+mode)%2 == 0 {
			args[i] = new(string)
		} else {
			args[i] = new([]byte)
		}
	}
	n, err := fn(args)
	message := ""
	if err != nil {
		message = err.Error()
	}
	fields := []string{strconv.Itoa(n), fmt.Sprintf("%x", message)}
	for _, arg := range args[:n] {
		switch v := arg.(type) {
		case *string:
			fields = append(fields, fmt.Sprintf("%x", *v))
		case *[]byte:
			fields = append(fields, fmt.Sprintf("%x", *v))
		}
	}
	return strings.Join(fields, ",")
}

func formattedStdin(file *os.File, format string, args []any) (int, error) {
	previous := os.Stdin
	os.Stdin = file
	defer func() { os.Stdin = previous }()
	return fmt.Scanf(format, args...)
}

func TestGoLeanFmtDoScanf(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_DO_SCANF_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	stdin, err := os.Create(filepath.Join(t.TempDir(), "stdin"))
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()
	scanner := bufio.NewScanner(file)
	for i := 1; scanner.Scan(); i++ {
		input, output, found := strings.Cut(scanner.Text(), "|")
		if !found {
			t.Fatalf("case %d: missing Lean output", i)
		}
		var count, length, mode int
		if _, err := fmt.Sscan(input, &count, &length, &mode); err != nil {
			t.Fatal(err)
		}
		if count < 0 || count > 3 || mode < 0 || mode > 1 {
			t.Fatalf("case %d: invalid fixture destinations (%d, %d)", i, count, mode)
		}
		fields := strings.Fields(input)[3:]
		bytes := make([]byte, len(fields))
		for j, field := range fields {
			b, err := strconv.ParseUint(field, 10, 8)
			if err != nil {
				t.Fatal(err)
			}
			bytes[j] = byte(b)
		}
		format, data := string(bytes[:length]), bytes[length:]
		text := string(data)
		rows := []string{
			scanfSnapshot(count, mode, func(a []any) (int, error) { return fmt.GoLeanFmtDoScanf(text, format, a) }),
			scanfSnapshot(count, mode, func(a []any) (int, error) { return fmt.Fscanf(strings.NewReader(text), format, a...) }),
			scanfSnapshot(count, mode, func(a []any) (int, error) { return fmt.Sscanf(text, format, a...) }),
		}
		if err := stdin.Truncate(int64(len(data))); err != nil {
			t.Fatal(err)
		}
		if _, err := stdin.WriteAt(data, 0); err != nil {
			t.Fatal(err)
		}
		if _, err := stdin.Seek(0, io.SeekStart); err != nil {
			t.Fatal(err)
		}
		rows = append(rows, scanfSnapshot(count, mode, func(a []any) (int, error) {
			return formattedStdin(stdin, format, a)
		}))
		if got := strings.Join(rows, "|"); got != output {
			t.Fatalf("case %d (%q %q %d): Go %s, Lean %s", i, format, text, count, got, output)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
