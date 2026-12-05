package fmt_test

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanFmtRuneAdapter(t *testing.T) {
	for _, example := range []struct {
		input []byte
		ops   int
		first []string
	}{
		{[]byte{0xe2, 'x'}, 3, []string{
			"65533,1,0,-65534,0,1,120", "true,65533,0,1,120", "65533,3,0,-65534,0,1,120",
		}},
		{[]byte{0xe2, 'x'}, 6, []string{
			"65533,1,0,-65534,0,1,120", "120,0,-65534,0,0",
		}},
		{nil, 4, []string{"true,0,0,0", "false,0,0,0"}},
	} {
		got := strings.Split(fmt.GoLeanFmtRuneAdapter(example.input, example.ops, 1), "|")
		for i, want := range example.first {
			if got[i] != want {
				t.Fatalf("fixed transition %d on %x: Go %s, expected %s", i, example.input, got[i], want)
			}
		}
	}

	file, err := os.Open(os.Getenv("GOLEAN_FMT_RUNE_ADAPTER_CASES"))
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
		var ops, ending int
		if _, err := fmt.Sscan(input, &ops, &ending); err != nil {
			t.Fatal(err)
		}
		fields := strings.Fields(input)[2:]
		data := make([]byte, len(fields))
		for j, field := range fields {
			b, err := strconv.ParseUint(field, 10, 8)
			if err != nil {
				t.Fatal(err)
			}
			data[j] = byte(b)
		}
		if got := fmt.GoLeanFmtRuneAdapter(data, ops, ending); got != output {
			t.Fatalf("case %d (%s): Go %s, Lean %s", i, input, got, output)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
