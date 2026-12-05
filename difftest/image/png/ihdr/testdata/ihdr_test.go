package png

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"image"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanPNGIHDR(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_PNG_IHDR_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Length                                                                  int
		W, H                                                                    uint32
		Depth, Color, Compression, Filter, Interlace, Count, Corrupt, CB, Level int
		Want                                                                    string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	status := func(err error, depth, color int) string {
		switch err {
		case nil:
			return "ok"
		case io.EOF:
			return "EOF"
		case io.ErrUnexpectedEOF:
			return "short"
		case FormatError("bad IHDR length"):
			return "length"
		case UnsupportedError("compression method"):
			return "compression"
		case UnsupportedError("filter method"):
			return "filter"
		case FormatError("invalid interlace method"):
			return "interlace"
		case FormatError("non-positive dimension"):
			return "dimension"
		case UnsupportedError("dimension overflow"):
			return "overflow"
		case FormatError("invalid checksum"):
			return "checksum"
		case UnsupportedError(fmt.Sprintf("bit depth %d, color type %d", depth, color)):
			return fmt.Sprintf("color:%d:%d", depth, color)
		default:
			return err.Error()
		}
	}
	for i, tc := range cases {
		data := binary.BigEndian.AppendUint32(nil, tc.W)
		data = binary.BigEndian.AppendUint32(data, tc.H)
		data = append(data, byte(tc.Depth), byte(tc.Color), byte(tc.Compression), byte(tc.Filter), byte(tc.Interlace))
		crc := crc32.ChecksumIEEE(append([]byte("IHDR"), data...))
		if tc.Corrupt == 1 {
			crc ^= 1
		}
		data = append(binary.BigEndian.AppendUint32(data, crc), 47)
		r := bytes.NewReader(data[:tc.Count])
		d := decoder{r: r, crc: crc32.NewIEEE()}
		d.crc.Write([]byte("IHDR"))
		err := d.parseIHDR(uint32(tc.Length))
		var output bytes.Buffer
		e := encoder{w: &output, m: image.NewGray(image.Rect(0, 0, int(tc.W%20), int(tc.H%20))), cb: tc.CB}
		e.tmp[8], e.tmp[9] = 165, 165
		e.writeIHDR()
		if e.err != nil {
			t.Fatal(e.err)
		}
		fields := make([]string, output.Len())
		for j, b := range output.Bytes() {
			fields[j] = strconv.Itoa(int(b))
		}
		got := fmt.Sprintf("%s|%d|%d|%d|%d|%d|%d|%t|%t|%d|%s", status(err, tc.Depth, tc.Color), tc.Count-r.Len(), d.width, d.height, d.depth, d.cb, d.interlace,
			cbPaletted(tc.CB), cbTrueColor(tc.CB), levelToZlib(CompressionLevel(tc.Level)), strings.Join(fields, ","))
		if got != tc.Want {
			t.Fatalf("case %d %+v: got %q; want %q", i, tc, got, tc.Want)
		}
	}
}
