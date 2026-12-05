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

func TestGoLeanNumericFields(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_TAR_NUMERIC_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	profiles := 0
	for scanner.Scan() {
		profiles++
		row, want, ok := strings.Cut(scanner.Text(), "\t")
		if !ok {
			t.Fatalf("profile %d has no expected result", profiles)
		}
		fields := strings.Fields(row)
		integer := func(text string) int64 {
			n, err := strconv.ParseInt(text, 10, 64)
			if err != nil {
				t.Fatal(err)
			}
			return n
		}
		width, x, octLen := int(integer(fields[1])), integer(fields[2]), int(integer(fields[3]))
		buf := make([]byte, len(fields)-4)
		for i, token := range fields[4:] {
			buf[i] = byte(integer(token))
		}
		oct, numeric := bytes.Repeat([]byte{0xee}, width), bytes.Repeat([]byte{0xee}, width)
		var of, nf formatter
		of.formatOctal(oct, x)
		nf.formatNumeric(numeric, x)
		render := func(field []byte, failure error) string {
			if failure != nil && failure != ErrFieldTooLong {
				t.Fatalf("unexpected formatter error %v", failure)
			}
			s := make([]string, len(field))
			for i, b := range field {
				s[i] = strconv.Itoa(int(b))
			}
			return fmt.Sprintf("%t:%s", failure == ErrFieldTooLong, strings.Join(s, ","))
		}
		var p parser
		parseOct := p.parseOctal(buf[:octLen])
		parseNum := p.parseNumeric(buf[octLen:])
		roundOct := p.parseOctal(oct)
		roundNum := p.parseNumeric(numeric)
		if p.err != nil {
			t.Fatalf("profile %d: unexpected parser error %v", profiles, p.err)
		}
		got := fmt.Sprintf("%s | %s | %d | %d | %d | %d", render(oct, of.err), render(numeric, nf.err),
			parseOct, parseNum, roundOct, roundNum)
		if got != want {
			t.Fatalf("profile %d %s: Go=%q, want %q", profiles, row, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if profiles != 50863 {
		t.Fatalf("read %d profiles, want 50863", profiles)
	}
}
