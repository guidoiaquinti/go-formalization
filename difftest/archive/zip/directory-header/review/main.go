package main

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Data []byte
	Want string
}

type header struct {
	flags, date                  uint16
	compressed, uncompressed     uint32
	compressed64, uncompressed64 uint64
	offset                       int64
	name, extra, comment         []byte
}

func base() header {
	return header{date: 33, compressed: 7, uncompressed: 8, compressed64: 7, uncompressed64: 8,
		offset: 9, name: []byte("x")}
}

func raw(h header) []byte {
	b := make([]byte, 46)
	binary.LittleEndian.PutUint32(b, 0x02014b50)
	for off, value := range map[int]uint16{4: 785, 6: 20, 8: h.flags, 10: 8, 14: h.date,
		28: uint16(len(h.name)), 30: uint16(len(h.extra)), 32: uint16(len(h.comment))} {
		binary.LittleEndian.PutUint16(b[off:], value)
	}
	for off, value := range map[int]uint32{16: 0x11223344, 20: h.compressed, 24: h.uncompressed,
		38: 55, 42: uint32(h.offset)} {
		binary.LittleEndian.PutUint32(b[off:], value)
	}
	return append(append(append(b, h.name...), h.extra...), h.comment...)
}

func receipt(h header, code int, nonUTF8 bool, sec, nsec int64, utc bool) string {
	return fmt.Sprintf("%d:785:20:%d:8:0:%d:287454020:%d:%d:%d:%d:55:%d:%t:%d:%d:0:%t|%s|%s|%s",
		code, h.flags, h.date, h.compressed, h.uncompressed, h.compressed64, h.uncompressed64,
		h.offset, nonUTF8, sec, nsec, utc, wire(h.name), wire(h.extra), wire(h.comment))
}

func wire(raw []byte) string {
	fields := make([]string, len(raw))
	for i, value := range raw {
		fields[i] = strconv.Itoa(int(value))
	}
	return strings.Join(fields, ",")
}

func extra(tag uint16, payload []byte) []byte {
	head := binary.LittleEndian.AppendUint16(nil, tag)
	head = binary.LittleEndian.AppendUint16(head, uint16(len(payload)))
	return append(head, payload...)
}

func scenarios() []struct {
	fixture
	wrong string
} {
	var rows []struct {
		fixture
		wrong string
	}
	add := func(data []byte, want, wrong string) {
		rows = append(rows, struct {
			fixture
			wrong string
		}{fixture{data, want}, wrong})
	}
	const initial = -62135596800
	const dos = 315532800
	const zeroSuffix = ":0:0:0:0:0:0:0:0:0:0:0:0:0:false:-62135596800:0:0:true|||"
	add(nil, "1"+zeroSuffix, "2"+zeroSuffix)
	h := base()
	add(raw(h)[:45], "2"+zeroSuffix, "1"+zeroSuffix)
	h.name = nil
	add(raw(base())[:46], receipt(h, 1, false, initial, 0, true), receipt(h, 2, false, initial, 0, true))

	h = base()
	h.name = []byte("é")
	add(raw(h), receipt(h, 0, true, dos, 0, true), receipt(h, 0, false, dos, 0, true))
	h.flags = 0x800
	h.comment = []byte{0xff}
	add(raw(h), receipt(h, 0, true, dos, 0, true), receipt(h, 0, false, dos, 0, true))

	h = base()
	h.compressed, h.uncompressed = math.MaxUint32, math.MaxUint32
	h.compressed64, h.uncompressed64 = math.MaxUint32, math.MaxUint32
	h.extra = extra(1, binary.LittleEndian.AppendUint64(nil, 17))
	want := h
	want.uncompressed64 = 17
	add(raw(h), receipt(want, 3, false, initial, 0, true), receipt(h, 3, false, initial, 0, true))

	h = base()
	h.offset = math.MaxUint32
	h.extra = append(extra(1, binary.LittleEndian.AppendUint64(nil, math.MaxUint32)),
		extra(1, binary.LittleEndian.AppendUint64(nil, math.MaxUint64))...)
	want = h
	want.offset = -1
	add(raw(h), receipt(want, 0, false, dos, 0, true), receipt(h, 0, false, dos, 0, true))

	h = base()
	h.date = 0
	h.extra = append(extra(13, []byte{0, 0, 0, 0, 123, 0, 0, 0}),
		extra(0x5455, []byte{1, 200, 1, 0, 0})...)
	h.extra = append(h.extra, 55, 0, 16, 0, 1)
	add(raw(h), receipt(h, 0, false, 456, 0, true), receipt(h, 0, false, 123, 0, true))

	h = base()
	h.extra = extra(0x5455, binary.LittleEndian.AppendUint32([]byte{1}, dos))
	add(raw(h), receipt(h, 0, false, dos, 0, false), receipt(h, 0, false, dos, 0, true))

	h = base()
	h.date = 0
	ticks := binary.LittleEndian.AppendUint64(nil, 116444736009876543)
	ntfs := append(make([]byte, 4), extra(1, append(ticks, make([]byte, 16)...))...)
	h.extra = extra(10, ntfs)
	add(raw(h), receipt(h, 0, false, 0, 987654300, true), receipt(h, 0, false, 0, 9876543, true))
	return rows
}

func main() {
	rows := scenarios()
	f, err := os.CreateTemp("", "golean-central-header-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range rows {
		must(enc.Encode(c.fixture))
		fmt.Fprint(&input, 0)
		for _, value := range c.Data {
			fmt.Fprint(&input, " ", value)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_ZIP_DIRECTORY_HEADER", f.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanDirectoryHeader",
		"difftest/archive/zip/directory-header/testdata/header_test.go"))
	for i, got := range check.LeanRows("godiff-zip-directory-header", len(rows), &input) {
		if got != rows[i].Want || got == rows[i].wrong {
			log.Fatalf("row %d: got %q, want %q, alternative %q", i, got, rows[i].Want, rows[i].wrong)
		}
	}
	log.Printf("%d independent literal headers rejected %d altered outcomes", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
