package png

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanPNGScanlineFilter(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_PNG_SCANLINE_FILTER_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Value, A, B, C, BPP int
		Current, Previous   []byte
		Want                string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	text := func(data []byte) string {
		parts := make([]string, len(data))
		for j, b := range data {
			parts[j] = strconv.Itoa(int(b))
		}
		return strings.Join(parts, ",")
	}
	refPredict := func(a, b, c byte) byte {
		p := int(a) + int(b) - int(c)
		best, distance := a, 1024
		for _, candidate := range []byte{a, b, c} {
			d := p - int(candidate)
			if d < 0 {
				d = -d
			}
			if d < distance {
				best, distance = candidate, d
			}
		}
		return best
	}
	for i, tc := range cases {
		var rows [nFilter][]byte
		rows[0] = append([]byte{0}, tc.Current...)
		for method := 1; method < nFilter; method++ {
			rows[method] = append([]byte{byte(method)}, bytes.Repeat([]byte{165}, len(tc.Current))...)
		}
		winner := filter(&rows, append([]byte{0}, tc.Previous...), tc.BPP)
		predict := paeth(byte(tc.A), byte(tc.B), byte(tc.C))
		if predict != refPredict(byte(tc.A), byte(tc.B), byte(tc.C)) {
			t.Fatalf("case %d: predictor violated reference selection", i)
		}
		restored := bytes.Clone(tc.Current)
		filterPaeth(restored, tc.Previous, tc.BPP)
		roundtrip := bytes.Clone(rows[ftPaeth][1:])
		if winner == ftPaeth {
			filterPaeth(roundtrip, tc.Previous, tc.BPP)
			if !bytes.Equal(roundtrip, tc.Current) {
				t.Fatalf("case %d: selected Paeth row did not round-trip", i)
			}
		}
		parts := make([]string, nFilter)
		for j, row := range rows {
			if row[0] != byte(j) {
				t.Fatalf("case %d: filter tag changed", i)
			}
			parts[j] = text(row[1:])
		}
		got := fmt.Sprintf("%d|%d|%d|%d|%s|%s", abs(tc.Value), abs8(byte(tc.A)), predict, winner, text(restored), strings.Join(parts, "|"))
		if got != tc.Want {
			t.Fatalf("case %d: got %q; want %q", i, got, tc.Want)
		}
	}
}
