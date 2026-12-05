package jpeg

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanJPEGHuffmanTables(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JPEG_HUFFMAN_TABLES_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Length, Size, Header, Shape, Seed, Baseline int
		Want                                        string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		var data [33]byte
		data[0] = byte(tc.Header)
		switch tc.Shape {
		case 0:
		case 1:
			data[1], data[2] = 255, 255
		case 18:
			data[2], data[3], data[9] = 1, 2, 2
		case 19:
			data[6] = 16
		default:
			data[1+tc.Shape%16] = byte(1 + tc.Seed%2)
		}
		for j := range 16 {
			data[17+j] = byte(tc.Seed + 17*j)
		}
		reader := bytes.NewReader(data[:tc.Size])
		d := decoder{r: reader, baseline: tc.Baseline == 1}
		for j := range d.tmp {
			d.tmp[j] = 165
		}
		for j := range d.huff {
			for k := range d.huff[j] {
				d.huff[j][k].nCodes = -1
			}
		}
		code := 0
		switch err := d.processDHT(tc.Length); err {
		case nil:
		case io.ErrUnexpectedEOF:
			code = 1
		case FormatError("DHT has wrong length"):
			code = 2
		case FormatError("bad Tc value"):
			code = 3
		case FormatError("bad Th value"):
			code = 4
		case FormatError("Huffman table has zero length"):
			code = 5
		case FormatError("Huffman table has excessive length"):
			code = 6
		default:
			t.Fatalf("case %d: unexpected error: %v", i, err)
		}
		fields := []string{fmt.Sprint(code), fmt.Sprint(d.bytes.i), fmt.Sprint(d.bytes.j),
			fmt.Sprint(reader.Len()), hex.EncodeToString(d.tmp[:])}
		for _, group := range d.huff {
			for _, table := range group {
				if table.nCodes == -1 {
					fields = append(fields, "-")
					continue
				}
				var lut [512]byte
				for j, v := range table.lut {
					lut[2*j], lut[2*j+1] = byte(v>>8), byte(v)
				}
				var ranges []string
				for j := range table.minCodes {
					for _, v := range []int32{table.minCodes[j], table.maxCodes[j], table.valsIndices[j]} {
						ranges = append(ranges, strconv.FormatInt(int64(v), 10))
					}
				}
				fields = append(fields, fmt.Sprintf("%d:%x:%x:%s", table.nCodes, lut, table.vals, strings.Join(ranges, ",")))
			}
		}
		if got := strings.Join(fields, "|"); got != tc.Want {
			t.Fatalf("case %d input (%d %d %d %d %d %d): Go %s, Lean %s", i, tc.Length, tc.Size, tc.Header, tc.Shape, tc.Seed, tc.Baseline, got, tc.Want)
		}
	}
}
