package byteorder

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type goLeanByteOrderFixture struct {
	Word         uint64
	Offset, Size int
	Backing      []byte
	Want         string
}

func goLeanByteOrderWire(data []byte) string {
	parts := make([]string, len(data))
	for i, v := range data {
		parts[i] = strconv.Itoa(int(v))
	}
	return strings.Join(parts, ",")
}

func goLeanBounds(call func()) (ok bool) {
	defer func() {
		if p := recover(); p != nil {
			bounds, ok := p.(runtime.Error)
			if !ok || !strings.Contains(bounds.Error(), "index out of range") {
				panic(p)
			}
		}
	}()
	call()
	return true
}

func TestGoLeanByteOrder(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FIPS_BYTEORDER"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for n := 0; ; n++ {
		var row goLeanByteOrderFixture
		if err := decoder.Decode(&row); err != nil {
			if err != io.EOF || n == 0 {
				t.Fatalf("row %d: %v", n, err)
			}
			break
		}
		var results []string
		start, end := row.Offset, row.Offset+row.Size
		for _, read := range []func([]byte) uint64{
			func(b []byte) uint64 { return uint64(LEUint16(b)) },
			func(b []byte) uint64 { return uint64(BEUint32(b)) }, BEUint64, LEUint64,
		} {
			var value uint64
			if goLeanBounds(func() { value = read(row.Backing[start:end]) }) {
				results = append(results, strconv.FormatUint(value, 10))
			} else {
				results = append(results, "bounds")
			}
		}
		for _, put := range []func([]byte, uint64){
			func(b []byte, v uint64) { BEPutUint16(b, uint16(v)) },
			func(b []byte, v uint64) { BEPutUint32(b, uint32(v)) }, BEPutUint64,
			func(b []byte, v uint64) { LEPutUint16(b, uint16(v)) }, LEPutUint64,
		} {
			back := slices.Clone(row.Backing)
			ok := goLeanBounds(func() { put(back[start:end], row.Word) })
			results = append(results, fmt.Sprintf("%t:%s", ok, goLeanByteOrderWire(back)))
		}
		for _, appendWord := range []func([]byte, uint64) []byte{
			func(b []byte, v uint64) []byte { return BEAppendUint16(b, uint16(v)) },
			func(b []byte, v uint64) []byte { return BEAppendUint32(b, uint32(v)) }, BEAppendUint64,
		} {
			back := slices.Clone(row.Backing)
			output := appendWord(back[start:end:len(back)], row.Word)
			reused := start < len(back) && &output[0] == &back[start]
			results = append(results, fmt.Sprintf("%t:%s:%s", reused, goLeanByteOrderWire(output), goLeanByteOrderWire(back)))
		}
		if got := strings.Join(results, "|"); got != row.Want {
			t.Fatalf("row %d %+v: Go %q", n, row, got)
		}
	}
}
