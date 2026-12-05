package png

import (
	"bytes"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanPNGIDATReader(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_PNG_IDAT_READER_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Data      []byte
		Remaining uint32
		Requests  []int
		Want      string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	status := func(err error) string {
		switch err {
		case nil:
			return "ok"
		case io.EOF:
			return "EOF"
		case io.ErrUnexpectedEOF:
			return "short"
		case FormatError("invalid checksum"):
			return "checksum"
		case FormatError("not enough pixel data"):
			return "not enough"
		case UnsupportedError("IDAT chunk length overflow"):
			return "overflow"
		default:
			return err.Error()
		}
	}
	for i, tc := range cases {
		source := bytes.NewReader(tc.Data)
		d := decoder{r: source, idatLength: tc.Remaining, crc: crc32.NewIEEE()}
		d.crc.Write([]byte("IDAT"))
		var rows []string
		for j, request := range tc.Requests {
			buf := bytes.Repeat([]byte{165}, request+1)
			n, err := d.Read(buf[:request])
			if n < 0 || n > request || !bytes.Equal(buf[n:], bytes.Repeat([]byte{165}, request+1-n)) {
				t.Fatalf("case %d operation %d: Read wrote outside returned prefix", i, j)
			}
			values := make([]string, n)
			for k, b := range buf[:n] {
				values[k] = strconv.Itoa(int(b))
			}
			rows = append(rows, fmt.Sprintf("%s:%s:%d:%d:%d", strings.Join(values, ","), status(err), source.Len(), d.idatLength, d.crc.Sum32()))
		}
		got := strings.Join(rows, "|")
		if got != tc.Want {
			t.Fatalf("case %d %+v: got %q; want %q", i, tc, got, tc.Want)
		}
	}
}
