package fmt_test

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanFmtBufferWrite(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_BUFFER_WRITE_CASES"))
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
		var r rune
		var b byte
		var dstLength, reserve int
		if _, err := fmt.Sscan(input, &r, &b, &dstLength, &reserve); err != nil {
			t.Fatal(err)
		}
		fields := strings.Fields(input)[4:]
		bytes := make([]byte, len(fields))
		for j, field := range fields {
			value, err := strconv.ParseUint(field, 10, 8)
			if err != nil {
				t.Fatal(err)
			}
			bytes[j] = byte(value)
		}
		dst, data := bytes[:dstLength], bytes[dstLength:]
		got, counts, errors := fmt.GoLeanFmtBufferWrite(dst, data, r, b, reserve)
		prefix := string(dst)
		text := prefix + string(data)
		want := []string{text, text, prefix + string([]byte{b}), prefix + string(r), text, text}
		encoded := make([]string, len(want))
		for j := range want {
			if got[j] != want[j] {
				t.Fatalf("case %d (%s), operation %d: Go %x, expected %x", i, input, j, got[j], want[j])
			}
			encoded[j] = hex.EncodeToString([]byte(want[j]))
		}
		for j := range counts {
			if counts[j] != len(data) || errors[j] != nil {
				t.Fatalf("case %d, writer %d: returned (%d, %v), expected (%d, nil)", i, j, counts[j], errors[j], len(data))
			}
			encoded[4+j] += "," + strconv.Itoa(len(data)) + ",nil"
		}
		if expected := strings.Join(encoded, "|"); output != expected {
			t.Fatalf("case %d (%s): Lean %s, expected %s", i, input, output, expected)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
