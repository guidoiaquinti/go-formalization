package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode, Fallback int
	Data           []byte
	Want           string
}

func makeArchive(comment string) []byte {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	must(w.SetComment(comment))
	f, err := w.CreateHeader(&zip.FileHeader{Name: "a", Method: zip.Store})
	must(err)
	_, err = f.Write([]byte{1, 2, 3})
	must(err)
	must(w.Close())
	return buf.Bytes()
}

func receipt(size, offset uint32, base int, comment string) string {
	b := []byte(comment)
	parts := make([]string, len(b))
	for i, x := range b {
		parts[i] = strconv.Itoa(int(x))
	}
	return fmt.Sprintf("0:0:1:1:%d:%d:%d:%s", size, offset, base, strings.Join(parts, ","))
}

func zip64() []byte {
	const at = 120
	data := make([]byte, at+56+20+22)
	r := data[at:]
	binary.LittleEndian.PutUint32(r, 0x06064b50)
	binary.LittleEndian.PutUint64(r[4:], 44)
	binary.LittleEndian.PutUint32(r[16:], 6)
	binary.LittleEndian.PutUint32(r[20:], 7)
	for i, v := range []uint64{8, 9, 24, 40} {
		binary.LittleEndian.PutUint64(r[24+8*i:], v)
	}
	loc := r[56:76]
	binary.LittleEndian.PutUint32(loc, 0x07064b50)
	binary.LittleEndian.PutUint64(loc[8:], at)
	binary.LittleEndian.PutUint32(loc[16:], 1)
	end := r[76:]
	binary.LittleEndian.PutUint32(end, 0x06054b50)
	binary.LittleEndian.PutUint16(end[10:], 0xffff)
	return data
}

func main() {
	const comment = "\xff\x00tail"
	plain := makeArchive(comment)
	footer := plain[len(plain)-22-len(comment):]
	dirSize := binary.LittleEndian.Uint32(footer[12:])
	dirOffset := binary.LittleEndian.Uint32(footer[16:])
	base := len(plain) * 2
	prefixed := append(make([]byte, base), plain...)
	fallback := bytes.Clone(prefixed)
	copy(fallback[dirOffset:], plain[dirOffset:dirOffset+dirSize])
	const longCommentLength = 1300
	longComment := strings.Repeat("a", longCommentLength)
	long := makeArchive(longComment)
	rows := []struct {
		label string
		fixture
		wrong string
	}{
		{"exact footer", fixture{0, 0, plain, receipt(dirSize, dirOffset, 0, comment)}, receipt(dirSize, dirOffset, 1, comment)},
		{"embedded ZIP base", fixture{0, 0, prefixed, receipt(dirSize, dirOffset, base, comment)}, receipt(dirSize, dirOffset, 0, comment)},
		{"compatible zero base", fixture{0, 1, fallback, receipt(dirSize, dirOffset, 0, comment)}, receipt(dirSize, dirOffset, base, comment)},
		{"longer second scan window", fixture{0, 0, long, receipt(dirSize, dirOffset, 0, longComment)}, "error:3"},
		{"injected ReaderAt failure", fixture{2, 0, plain, "error:2"}, "error:1"},
		{"EOF with complete footer bytes", fixture{1, 0, plain, receipt(dirSize, dirOffset, 0, comment)}, "error:1"},
		{"ZIP64 replaces classic fields", fixture{0, 0, zip64(), "6:7:8:9:24:40:56:"}, "0:0:0:65535:0:0:196:"},
	}
	file, err := os.CreateTemp("", "golean-zip-directory-end-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input strings.Builder
	for _, row := range rows {
		must(enc.Encode(row.fixture))
		fmt.Fprint(&input, row.Mode, " ", row.Fallback)
		for _, b := range row.Data {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIP_DIRECTORY_END", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanDirectoryEnd", "difftest/archive/zip/directory-end/testdata/end_test.go"))
	for i, got := range check.LeanRows("godiff-zip-directory-end", len(rows), strings.NewReader(input.String())) {
		row := rows[i]
		if got != row.Want || got == row.wrong {
			log.Fatalf("%s: got %q, want %q", row.label, got, row.Want)
		}
	}
	log.Printf("%d independent directory-end cases rejected %d altered receipts", len(rows), len(rows))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
