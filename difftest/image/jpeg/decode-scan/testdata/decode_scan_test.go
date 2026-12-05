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

var scanErrors = map[error]int{
	FormatError("missing SOF marker"):                                      1,
	FormatError("SOS has wrong length"):                                    2,
	io.ErrUnexpectedEOF:                                                    3,
	FormatError("SOS length inconsistent with number of components"):       4,
	FormatError("unknown component selector"):                              5,
	FormatError("repeated component selector"):                             6,
	FormatError("bad Td value"):                                            7,
	FormatError("bad Ta value"):                                            8,
	FormatError("total sampling factors too large"):                        9,
	FormatError("bad spectral selection bounds"):                           10,
	FormatError("progressive AC coefficients for more than one component"): 11,
	FormatError("bad successive approximation values"):                     12,
	errShortHuffmanData:                                                    13,
	errMissingFF00:                                                         14,
	FormatError("uninitialized Huffman table"):                             16,
	FormatError("bad Huffman code"):                                        17,
	UnsupportedError("excessive DC component"):                             18,
	FormatError("unexpected Huffman code"):                                 19,
	FormatError("too many coefficients"):                                   20,
	FormatError("bad RST marker"):                                          22,
}

func scanTestTable(symbol byte) huffman {
	h := huffman{nCodes: 1}
	h.vals[0] = symbol
	for j := 1; j < len(h.minCodes); j++ {
		h.minCodes[j], h.maxCodes[j], h.valsIndices[j] = -1, -1, -1
	}
	for j := range 128 {
		h.lut[j] = uint16(symbol)<<8 | 2
	}
	return h
}

func TestGoLeanJPEGDecodeScan(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JPEG_DECODE_SCAN_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Length, N, W, H, Progressive, Baseline, Interval, DC, AC int
		Data                                                     []byte
		Want                                                     string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		reader := bytes.NewReader(tc.Data)
		d := decoder{r: reader, nComp: tc.N, width: tc.W, height: tc.H, maxH: 1, maxV: 1,
			progressive: tc.Progressive == 1, baseline: tc.Baseline == 1, ri: tc.Interval}
		for j := range d.comp {
			d.comp[j] = component{c: byte(j + 1), h: 1, v: 1, expandH: 1, expandV: 1}
			d.huff[0][j], d.huff[1][j] = scanTestTable(byte(tc.DC)), scanTestTable(byte(tc.AC))
			for k := range d.quant[j] {
				d.quant[j][k] = 1
			}
		}
		var code int
		if err := d.processSOS(tc.Length); err != nil {
			var ok bool
			if code, ok = scanErrors[err]; !ok {
				t.Fatalf("case %d: unexpected error: %v", i, err)
			}
		}
		planes := "-"
		if d.img1 != nil {
			planes = hex.EncodeToString(d.img1.Pix) + ":::"
		} else if d.img3 != nil {
			planes = fmt.Sprintf("%x:%x:%x:%x", d.img3.Y, d.img3.Cb, d.img3.Cr, d.blackPix)
		}
		var got strings.Builder
		fmt.Fprintf(&got, "%d|%d|%d|%d|%d|%d|%d|%d|%d|%x|%s", code, d.eobRun, d.bits.a, d.bits.n, d.bits.m,
			d.bytes.i, d.bytes.nUnreadable, d.bytes.j, reader.Len(), d.tmp, planes)
		for _, blocks := range d.progCoeffs {
			if blocks == nil {
				got.WriteString("|-")
			} else {
				got.WriteByte('|')
				for j, b := range blocks {
					for k, v := range b {
						if j+k != 0 {
							got.WriteByte(',')
						}
						got.WriteString(strconv.FormatInt(int64(v), 10))
					}
				}
			}
		}
		if got.String() != tc.Want {
			t.Fatalf("case %d %+v: Go %s", i, tc, got.String())
		}
	}
}
