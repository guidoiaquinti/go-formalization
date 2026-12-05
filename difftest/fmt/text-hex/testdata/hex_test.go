package fmt_test

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"testing"
)

func specTextHex(data []byte, width, prec, flags int) string {
	if flags&2 != 0 && prec < len(data) {
		data = data[:prec]
	}
	digits := hex.EncodeToString(data)
	prefix := "0x"
	if flags&64 != 0 {
		digits = strings.ToUpper(digits)
		prefix = "0X"
	}
	if flags&16 == 0 || digits == "" {
		prefix = ""
	}
	body := prefix + digits
	if flags&32 != 0 {
		pairs := make([]string, len(data))
		for i := range pairs {
			pairs[i] = prefix + digits[2*i:2*i+2]
		}
		body = strings.Join(pairs, " ")
	}
	if flags&1 == 0 || width <= len(body) {
		return ":" + body
	}
	pad := width - len(body)
	if flags&4 != 0 {
		return ":" + body + strings.Repeat(" ", pad)
	}
	if flags&8 != 0 {
		return ":" + strings.Repeat("0", pad) + body
	}
	return ":" + strings.Repeat(" ", pad) + body
}

func TestGoLeanFmtTextHex(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_TEXT_HEX_CASES"))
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
		fields := strings.SplitN(input, " ", 4)
		var width, prec, flags int
		if _, err := fmt.Sscan(input, &width, &prec, &flags); err != nil {
			t.Fatal(err)
		}
		data, err := hex.DecodeString(fields[3])
		if err != nil {
			t.Fatal(err)
		}
		if data == nil {
			data = []byte{}
		}
		normal := specTextHex(data, width, prec, flags)
		empty := specTextHex(nil, width, 0, flags|2)
		want := []string{normal, normal, normal, empty, normal, empty, empty}
		lean := strings.Split(output, "|")
		got := fmt.GoLeanFmtTextHex(data, width, prec, flags)
		for j := range want {
			leanWant := hex.EncodeToString([]byte(want[j]))
			if got[j] != want[j] || lean[j] != leanWant {
				t.Fatalf("case %d (%s), call %d: Go %x, Lean %s, expected %s", i, input, j, got[j], lean[j], leanWant)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
