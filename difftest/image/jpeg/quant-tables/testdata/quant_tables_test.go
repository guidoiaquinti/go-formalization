package jpeg

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

func TestGoLeanJPEGQuantTables(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JPEG_QUANT_TABLES_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Length, Size, First, Second, Seed int
		Want                              string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		data := make([]byte, tc.Size)
		for j := 1; j < len(data); j++ {
			k := j - 1
			data[j] = byte(tc.Seed + 17*k + 3*k*k)
		}
		if len(data) != 0 {
			data[0] = byte(tc.First)
		}
		split := 65
		if tc.First/16 == 1 {
			split = 129
		}
		if len(data) > split {
			data[split] = byte(tc.Second)
		}
		reader := bytes.NewReader(data)
		d := decoder{r: reader}
		for j := range d.tmp {
			d.tmp[j] = 165
		}
		for j := range d.quant {
			for k := range d.quant[j] {
				d.quant[j][k] = 65536
			}
		}
		code := 0
		switch err := d.processDQT(tc.Length); err {
		case nil:
		case io.ErrUnexpectedEOF:
			code = 1
		case FormatError("bad Tq value"):
			code = 2
		case FormatError("bad Pq value"):
			code = 3
		case FormatError("DQT has wrong length"):
			code = 4
		default:
			t.Fatalf("case %d: unexpected error: %v", i, err)
		}
		fields := []string{fmt.Sprint(code), fmt.Sprint(d.bytes.i), fmt.Sprint(d.bytes.j),
			fmt.Sprint(reader.Len()), hex.EncodeToString(d.tmp[:])}
		for _, table := range d.quant {
			if table[0] == 65536 {
				fields = append(fields, "-")
				continue
			}
			var raw [128]byte
			for j, v := range table {
				raw[2*j], raw[2*j+1] = byte(v>>8), byte(v)
			}
			fields = append(fields, hex.EncodeToString(raw[:]))
		}
		if got := strings.Join(fields, "|"); got != tc.Want {
			t.Fatalf("case %d input (%d %d %d %d %d): Go %s, Lean %s", i, tc.Length, tc.Size, tc.First, tc.Second, tc.Seed, got, tc.Want)
		}
	}
}
