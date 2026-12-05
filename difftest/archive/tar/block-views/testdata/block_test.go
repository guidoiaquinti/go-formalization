package tar

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanBlockViews(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_TAR_BLOCK_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	profiles := 0
	renderBytes := func(data []byte) string {
		s := make([]string, len(data))
		for i, b := range data {
			s[i] = strconv.Itoa(int(b))
		}
		return strings.Join(s, ",")
	}
	for scanner.Scan() {
		profiles++
		row, want, ok := strings.Cut(scanner.Text(), "\t")
		if !ok {
			t.Fatalf("profile %d has no expected result", profiles)
		}
		fields := strings.Fields(row)
		integer := func(text string) int {
			n, err := strconv.Atoi(text)
			if err != nil {
				t.Fatal(err)
			}
			return n
		}
		offset, base, step := integer(fields[0]), integer(fields[1]), integer(fields[2])
		width, fill, prior := integer(fields[3]), integer(fields[4]), integer(fields[5])
		var b block
		for i := range b {
			b[i] = byte(base + i*step)
		}
		views := [][]byte{b.toV7()[:], b.toGNU()[:], b.toSTAR()[:], b.toUSTAR()[:], b.toSparse()}
		rendered := make([]string, len(views))
		for i, view := range views {
			if len(view) != len(b) || cap(view) != len(b) || &view[0] != &b[0] {
				t.Fatalf("profile %d view %d: unexpected shape or detached storage", profiles, i)
			}
			before := view[offset]
			view[offset] = ^before
			rendered[i] = fmt.Sprintf("%d %d %d", len(view), before, b[offset])
			view[offset] = before
		}
		b.reset()
		total := 0
		for _, value := range b {
			total += int(value)
		}

		source := make([]byte, len(fields)-6)
		for i, token := range fields[6:] {
			source[i] = byte(integer(token))
		}
		field := bytes.Repeat([]byte{byte(fill)}, width)
		errors := []error{nil, ErrFieldTooLong, ErrHeader}
		f := formatter{err: errors[prior]}
		f.formatString(field, string(source))
		errorState := -1
		for i, failure := range errors {
			if f.err == failure {
				errorState = i
			}
		}
		p := parser{err: ErrHeader}
		parsed := p.parseString(source)
		if p.err != ErrHeader {
			t.Fatalf("profile %d: parseString modified the prior parser error", profiles)
		}
		got := fmt.Sprintf("%s | %d %d | %d:%s | [%s]", strings.Join(rendered, " | "),
			len(b), total, errorState, renderBytes(field), renderBytes([]byte(parsed)))
		if got != want {
			t.Fatalf("profile %d %s: Go=%q, want %q", profiles, row, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if profiles != 53472 {
		t.Fatalf("read %d profiles, want 53472", profiles)
	}
}
