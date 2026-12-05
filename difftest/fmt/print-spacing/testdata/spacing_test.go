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

type spacingNamedString string
type spacingMethod struct{}

func (spacingMethod) String() string { return "method" }

var errSpacingWriter = errors.New("scripted write error")

type spacingWriter struct {
	mode  int
	calls int
	text  string
}

func (w *spacingWriter) Write(data []byte) (int, error) {
	w.calls++
	w.text += string(data)
	switch w.mode {
	case 0:
		return len(data), nil
	case 1:
		return len(data) / 2, errSpacingWriter
	case 2:
		return len(data) / 2, nil
	default:
		return 0, errSpacingWriter
	}
}

func spacingSnapshot(text string, count, status, calls int) string {
	return fmt.Sprintf("%x,%d,%d,%d", text, count, status, calls)
}

func captureSpacingStdout(file *os.File, call func(...any) (int, error), args []any) (int, error) {
	previous := os.Stdout
	os.Stdout = file
	defer func() { os.Stdout = previous }()
	return call(args...)
}

func TestGoLeanFmtPrintSpacing(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_PRINT_SPACING_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	stdout, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
	if err != nil {
		t.Fatal(err)
	}
	defer stdout.Close()
	closed, err := os.Create(filepath.Join(t.TempDir(), "closed"))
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
		fields := strings.Fields(input)[1:]
		var args []any
		var text []string
		var plain strings.Builder
		previousString := true
		for j := 0; j < len(fields); j += 2 {
			kind, err := strconv.Atoi(fields[j])
			if err != nil {
				t.Fatal(err)
			}
			n, err := strconv.ParseInt(fields[j+1], 10, 64)
			if err != nil {
				t.Fatal(err)
			}
			var arg any
			var piece string
			switch kind {
			case 0:
				arg = ""
			case 1:
				piece = "\xff\x00"
				arg = piece
			case 2:
				piece = "界"
				arg = spacingNamedString(piece)
			case 3:
				arg, piece = n, strconv.FormatInt(n, 10)
			case 4:
				arg, piece = n != 0, strconv.FormatBool(n != 0)
			case 5:
				piece = "<nil>"
			case 6:
				arg, piece = spacingMethod{}, "method"
			default:
				t.Fatalf("case %d: invalid argument kind %d", i, kind)
			}
			isString := kind < 3
			if !previousString && !isString {
				plain.WriteByte(' ')
			}
			plain.WriteString(piece)
			previousString = isString
			args, text = append(args, arg), append(text, piece)
		}
		print, line := fmt.GoLeanFmtPrintSpacing(args)
		plainText, lineText := plain.String(), strings.Join(text, " ")+"\n"
		dst := []byte{255, 0}
		got := []string{
			fmt.Sprintf("%x", print), fmt.Sprintf("%x", line),
			fmt.Sprintf("%x", fmt.Sprint(args...)), fmt.Sprintf("%x", fmt.Sprintln(args...)),
			fmt.Sprintf("%x", fmt.Append(append([]byte(nil), dst...), args...)),
			fmt.Sprintf("%x", fmt.Appendln(append([]byte(nil), dst...), args...)),
		}
		want := []string{
			fmt.Sprintf("%x", ":"+plainText), fmt.Sprintf("%x", ":"+lineText),
			fmt.Sprintf("%x", plainText), fmt.Sprintf("%x", lineText),
			fmt.Sprintf("%x", string(dst)+plainText), fmt.Sprintf("%x", string(dst)+lineText),
		}
		for mode := range 4 {
			for _, method := range []struct {
				call func(io.Writer, ...any) (int, error)
				text string
			}{{fmt.Fprint, plainText}, {fmt.Fprintln, lineText}} {
				writer := &spacingWriter{mode: mode}
				n, err := method.call(writer, args...)
				status := 0
				if err == errSpacingWriter {
					status = 1
				} else if err != nil {
					t.Fatalf("case %d: unexpected writer error %v", i, err)
				}
				got = append(got, spacingSnapshot(writer.text, n, status, writer.calls))
				counts := []int{len(method.text), len(method.text) / 2, len(method.text) / 2, 0}
				want = append(want, spacingSnapshot(method.text, counts[mode], mode%2, 1))
			}
		}
		stdoutMethods := []struct {
			call func(...any) (int, error)
			text string
		}{{fmt.Print, plainText}, {fmt.Println, lineText}}
		for _, method := range stdoutMethods {
			n, err := captureSpacingStdout(stdout, method.call, args)
			if err != nil {
				t.Fatalf("case %d: unexpected stdout error %v", i, err)
			}
			end, err := stdout.Seek(0, io.SeekCurrent)
			if err != nil || end < offset {
				t.Fatalf("case %d: invalid stdout offset %d: %v", i, end, err)
			}
			bytes := make([]byte, end-offset)
			if len(bytes) > 0 {
				if _, err := stdout.ReadAt(bytes, offset); err != nil {
					t.Fatal(err)
				}
			}
			offset = end
			got = append(got, fmt.Sprintf("%x,%d,0", bytes, n))
			want = append(want, fmt.Sprintf("%x,%d,0", method.text, len(method.text)))
		}
		for _, method := range stdoutMethods {
			n, err := captureSpacingStdout(closed, method.call, args)
			if !errors.Is(err, os.ErrClosed) {
				t.Fatalf("case %d: closed stdout returned (%d, %v)", i, n, err)
			}
			got = append(got, fmt.Sprintf(",%d,1", n))
			want = append(want, ",0,1")
		}
		if g, expected := strings.Join(got, "|"), strings.Join(want, "|"); g != expected || output != expected {
			t.Fatalf("case %d (%s): Go %s, Lean %s, expected %s", i, input, g, output, expected)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
