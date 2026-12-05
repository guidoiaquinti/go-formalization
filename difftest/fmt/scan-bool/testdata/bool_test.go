package fmt_test

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func specBool(text string, verb rune) string {
	body := strings.TrimLeftFunc(text, unicode.IsSpace)
	count := utf8.RuneCountInString(text[:len(text)-len(body)])
	if body == "" {
		return fmt.Sprintf("1,false,%d,,,true", count)
	}
	if verb != 't' && verb != 'v' {
		return fmt.Sprintf("2,false,%d,,%x,false", count, body)
	}
	first, width := utf8.DecodeRuneInString(body)
	rest := body[width:]
	count++
	var tail string
	value := first == '1'
	switch first {
	case 'T', 't':
		tail, value = "rue", true
	case 'F', 'f':
		tail = "alse"
	}
	n := 0
	for n < len(rest) && n < len(tail) && (rest[n] == tail[n] || rest[n]+32 == tail[n]) {
		n++
	}
	eof := n == len(rest) && n < len(tail)
	tag := 0
	if n > 0 && n < len(tail) {
		tag, value = 3, false
	}
	return fmt.Sprintf("%d,%t,%d,%x,%x,%t", tag, value, count+n, rest[:n], rest[n:], eof)
}

func TestGoLeanFmtScanBool(t *testing.T) {
	t.Run("unrecognized-leading-rune", func(t *testing.T) {
		value := true
		n, err := fmt.Sscanf("?", "%t", &value)
		if n != 1 || err != nil || value {
			t.Fatalf("pinned malformed boolean result changed: n=%d err=%v value=%t", n, err, value)
		}
		n, err = fmt.Sscanf("tr?", "%t", &value)
		if n != 0 || err == nil || err.Error() != "syntax error scanning boolean" {
			t.Fatalf("pinned partial boolean result changed: n=%d err=%v", n, err)
		}
	})

	file, err := os.Open(os.Getenv("GOLEAN_FMT_SCAN_BOOL_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for i := 1; scanner.Scan(); i++ {
		input, output, found := strings.Cut(scanner.Text(), "|")
		if !found {
			t.Fatalf("case %d: missing Lean output", i)
		}
		fields := strings.Fields(input)
		word, err := strconv.ParseInt(fields[0], 10, 32)
		if err != nil {
			t.Fatal(err)
		}
		verb := rune(word)
		data := make([]byte, len(fields)-1)
		for j := range data {
			b, err := strconv.ParseUint(fields[j+1], 10, 8)
			if err != nil {
				t.Fatal(err)
			}
			data[j] = byte(b)
		}
		want := specBool(string(data), verb)
		if got := fmt.GoLeanFmtScanBool(string(data), verb); got != want || output != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s, expected %s", i, input, got, output, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
