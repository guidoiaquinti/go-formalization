package comment

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanLexicalBytes(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_DOC_COMMENT_LEXICAL_BYTES_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 {
			t.Fatalf("short input row %q", scanner.Text())
		}
		switch fields[0] {
		case "0":
			length, err := strconv.Atoi(fields[1])
			if err != nil || length < 0 || length > len(fields)-2 {
				t.Fatalf("invalid prefix row %q", scanner.Text())
			}
			raw := make([]byte, len(fields)-2)
			for i, field := range fields[2:] {
				c, err := strconv.ParseUint(field, 10, 8)
				if err != nil {
					t.Fatal(err)
				}
				raw[i] = byte(c)
			}
			left, right := string(raw[:length]), string(raw[length:])
			want := left[:min(len(left), len(right))]
			for !strings.HasPrefix(right, want) {
				want = want[:len(want)-1]
			}
			if got := commonPrefix(left, right); got != want {
				t.Fatalf("commonPrefix(%q, %q) = %q, want %q", left, right, got, want)
			}
		case "1":
			c, err := strconv.ParseUint(fields[1], 10, 8)
			if err != nil || len(fields) != 2 {
				t.Fatalf("invalid identifier row %q", scanner.Text())
			}
			want := strings.ContainsRune("0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ_abcdefghijklmnopqrstuvwxyz", rune(c))
			if got := isIdentASCII(byte(c)); got != want {
				t.Fatalf("isIdentASCII(%d) = %t, want %t", c, got, want)
			}
		default:
			t.Fatalf("unknown input row %q", scanner.Text())
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
