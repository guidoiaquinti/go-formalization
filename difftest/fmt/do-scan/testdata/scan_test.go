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

func scanSnapshot(targets []int, scan func([]any) (int, error)) string {
	args := make([]any, len(targets))
	for i, target := range targets {
		switch target {
		case 0:
			args[i] = new(string)
		case 1:
			args[i] = new([]byte)
		case 2:
			args[i] = 3
		case 3:
			args[i] = new(struct{})
		}
	}
	n, err := scan(args)
	message := "nil"
	if err != nil {
		message = err.Error()
	}
	fields := []string{strconv.Itoa(n), message}
	for _, arg := range args[:n] {
		switch value := arg.(type) {
		case *string:
			fields = append(fields, fmt.Sprintf("%x", *value))
		case *[]byte:
			fields = append(fields, fmt.Sprintf("%x", *value))
		}
	}
	return strings.Join(fields, ",")
}

func scanWithStdin(stdin *os.File, line bool, args []any) (int, error) {
	old := os.Stdin
	os.Stdin = stdin
	defer func() { os.Stdin = old }()
	if line {
		return fmt.Scanln(args...)
	}
	return fmt.Scan(args...)
}

func TestGoLeanFmtDoScan(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_DO_SCAN_CASES"))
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
		fields := strings.Fields(input)
		length, err := strconv.Atoi(fields[0])
		if err != nil {
			t.Fatal(err)
		}
		data := make([]byte, length)
		for j := range data {
			b, err := strconv.ParseUint(fields[1+j], 10, 8)
			if err != nil {
				t.Fatal(err)
			}
			data[j] = byte(b)
		}
		var targets []int
		for _, field := range fields[1+length:] {
			target, err := strconv.Atoi(field)
			if err != nil {
				t.Fatal(err)
			}
			targets = append(targets, target)
		}
		text := string(data)
		rows := []string{
			scanSnapshot(targets, func(a []any) (int, error) { return fmt.GoLeanFmtDoScan(text, false, a) }),
			scanSnapshot(targets, func(a []any) (int, error) { return fmt.GoLeanFmtDoScan(text, true, a) }),
			scanSnapshot(targets, func(a []any) (int, error) { return fmt.Fscan(strings.NewReader(text), a...) }),
			scanSnapshot(targets, func(a []any) (int, error) { return fmt.Fscanln(strings.NewReader(text), a...) }),
			scanSnapshot(targets, func(a []any) (int, error) { return fmt.Sscan(text, a...) }),
			scanSnapshot(targets, func(a []any) (int, error) { return fmt.Sscanln(text, a...) }),
		}
		if err := stdin.Truncate(int64(len(data))); err != nil {
			t.Fatal(err)
		}
		if _, err := stdin.WriteAt(data, 0); err != nil {
			t.Fatal(err)
		}
		for _, line := range []bool{false, true} {
			if _, err := stdin.Seek(0, io.SeekStart); err != nil {
				t.Fatal(err)
			}
			rows = append(rows, scanSnapshot(targets, func(a []any) (int, error) {
				return scanWithStdin(stdin, line, a)
			}))
		}
		if got := strings.Join(rows, "|"); got != output {
			t.Fatalf("case %d (%q %v): Go %s, Lean %s", i, text, targets, got, output)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
