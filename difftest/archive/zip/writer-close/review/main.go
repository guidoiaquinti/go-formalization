package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Closed, Last, Failure bool
	Offset                int64
	Limit                 int
	Comment               []byte
	Want                  string
}

func receipt(code int, closed, removed bool, data []byte) string {
	fields := make([]string, len(data))
	for i, b := range data {
		fields[i] = strconv.Itoa(int(b))
	}
	return fmt.Sprintf("%d:%t:%t:%s", code, closed, removed, strings.Join(fields, ","))
}

func footer(offset, directorySize uint32, entries uint16, comment []byte) []byte {
	raw := make([]byte, 22)
	binary.LittleEndian.PutUint32(raw, 0x06054b50)
	binary.LittleEndian.PutUint16(raw[8:], entries)
	binary.LittleEndian.PutUint16(raw[10:], entries)
	binary.LittleEndian.PutUint32(raw[12:], directorySize)
	binary.LittleEndian.PutUint32(raw[16:], offset)
	binary.LittleEndian.PutUint16(raw[20:], uint16(len(comment)))
	return append(raw, comment...)
}

func zip64(offset uint64) []byte {
	raw := make([]byte, 56+20)
	binary.LittleEndian.PutUint32(raw, 0x06064b50)
	binary.LittleEndian.PutUint64(raw[4:], 44)
	binary.LittleEndian.PutUint16(raw[12:], 45)
	binary.LittleEndian.PutUint16(raw[14:], 45)
	binary.LittleEndian.PutUint64(raw[48:], offset)
	binary.LittleEndian.PutUint32(raw[56:], 0x07064b50)
	binary.LittleEndian.PutUint64(raw[64:], offset)
	binary.LittleEndian.PutUint32(raw[72:], 1)
	return append(raw, footer(math.MaxUint32, 0, 0, nil)...)
}

func main() {
	comment := []byte{0xff, 0, 0x41}
	raw := footer(0, 0, 0, comment)
	rows := []struct {
		label string
		fixture
		wrong string
	}{
		{"normal footer with opaque comment", fixture{Limit: -1, Comment: comment, Want: receipt(0, true, false, raw)}, receipt(0, true, false, footer(0, 0, 0, nil))},
		{"closed writer rejects", fixture{Closed: true, Limit: -1, Want: receipt(2, true, false, nil)}, receipt(0, true, false, raw)},
		{"last error outranks repeat close", fixture{Closed: true, Last: true, Failure: true, Limit: -1, Want: receipt(1, true, false, nil)}, receipt(2, true, false, nil)},
		{"previous success clears pointer", fixture{Last: true, Limit: -1, Want: receipt(0, true, true, footer(0, 0, 0, nil))}, receipt(0, true, false, footer(0, 0, 0, nil))},
		{"sink error preserves accepted prefix", fixture{Last: true, Limit: 7, Comment: comment, Want: receipt(3, true, true, raw[:7])}, receipt(3, true, true, nil)},
		{"ZIP32 immediately below sentinel", fixture{Offset: math.MaxUint32 - 1, Limit: -1, Want: receipt(0, true, false, footer(math.MaxUint32-1, 0, 0, nil))}, receipt(0, true, false, zip64(math.MaxUint32-1))},
		{"ZIP64 starts at sentinel", fixture{Offset: math.MaxUint32, Limit: -1, Want: receipt(0, true, false, zip64(math.MaxUint32))}, receipt(0, true, false, footer(math.MaxUint32, 0, 0, nil))},
	}
	file, err := os.CreateTemp("", "golean-zip-writer-close-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input strings.Builder
	bit := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	for _, row := range rows {
		must(enc.Encode(row.fixture))
		fmt.Fprint(&input, bit(row.Closed), " -2 ", bit(row.Last), " -2 ", bit(row.Failure), " -2 ", row.Offset, " -2 ", row.Limit, " -2")
		for _, b := range row.Comment {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIP_WRITER_CLOSE", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanWriterClose", "difftest/archive/zip/writer-close/testdata/close_test.go"))
	for i, got := range check.LeanRows("godiff-zip-writer-close", len(rows), strings.NewReader(input.String())) {
		row := rows[i]
		if got != row.Want || got == row.wrong {
			log.Fatalf("%s: got %q, want %q", row.label, got, row.Want)
		}
	}
	roundTrip()
	log.Printf("%d writer-close literals rejected %d alternate receipts; ZIP round trip passed", len(rows), len(rows))
}
func roundTrip() {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	entry, err := w.Create("final")
	must(err)
	_, err = entry.Write([]byte{7, 0, 255})
	must(err)
	must(w.Close())
	r, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	must(err)
	if len(r.File) != 1 || r.File[0].Name != "final" {
		log.Fatal("close did not publish final file")
	}
	f, err := r.File[0].Open()
	must(err)
	payload, err := io.ReadAll(f)
	must(err)
	must(f.Close())
	if !bytes.Equal(payload, []byte{7, 0, 255}) {
		log.Fatalf("final payload %x", payload)
	}
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
