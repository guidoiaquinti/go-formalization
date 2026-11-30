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
	Mode, Prefix int
	Strict       bool
	Data         []byte
	Want         string
}

func makeArchive(name, comment string) []byte {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	must(w.SetComment(comment))
	f, err := w.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
	must(err)
	_, err = f.Write([]byte{2, 0, 255})
	must(err)
	must(w.Close())
	return buf.Bytes()
}

func octets(text string) string {
	fields := make([]string, len(text))
	for i, b := range []byte(text) {
		fields[i] = strconv.Itoa(int(b))
	}
	return strings.Join(fields, ",")
}

func main() {
	plain := makeArchive("a", "")
	insecure := makeArchive("../x", "")
	prefix := len(plain) * 2
	prefixed := append(make([]byte, prefix), plain...)
	comment := strings.Repeat("z", 30)
	wrongCount := makeArchive("a", comment)
	eocd := wrongCount[len(wrongCount)-22-len(comment):]
	binary.LittleEndian.PutUint16(eocd[8:], 2)
	binary.LittleEndian.PutUint16(eocd[10:], 2)
	rows := []struct {
		label string
		fixture
		wrong string
	}{
		{"empty archive bytes rejected", fixture{Want: "3:false:false:0||"}, "0:true:false:0||"},
		{"matching one ignores terminal short", fixture{Data: plain, Want: "0:true:true:0||0:97"}, "6:true:true:0||0:97"},
		{"prefix rebases file offsets", fixture{Prefix: prefix, Data: prefixed, Want: fmt.Sprintf("0:true:true:%d||%d:97", prefix, prefix)}, "0:true:true:0||0:97"},
		{"insecure path retains file", fixture{Strict: true, Data: insecure, Want: "7:true:true:0||0:46,46,47,120"}, "7:false:false:0||"},
		{"relaxed path accepts", fixture{Data: insecure, Want: "0:true:true:0||0:46,46,47,120"}, "7:true:true:0||0:46,46,47,120"},
		{"count mismatch retains parsed file and comment", fixture{Data: wrongCount, Want: "3:true:true:0|" + octets(comment) + "|0:97"}, "0:true:true:0|" + octets(comment) + "|0:97"},
		{"ReaderAt failure prevents initialization", fixture{Mode: 4, Data: plain, Want: "2:false:false:0||"}, "3:false:false:0||"},
	}
	file, err := os.CreateTemp("", "golean-zip-reader-init-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input strings.Builder
	for _, row := range rows {
		must(enc.Encode(row.fixture))
		strict := 0
		if row.Strict {
			strict = 1
		}
		fmt.Fprint(&input, strict, " ", row.Mode, " ", row.Prefix+20)
		for _, b := range row.Data {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIP_READER_INIT", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanZipReaderInit", "difftest/archive/zip/reader-init/testdata/init_test.go"))
	for i, got := range check.LeanRows("godiff-zip-reader-init", len(rows), strings.NewReader(input.String())) {
		row := rows[i]
		if got != row.Want || got == row.wrong {
			log.Fatalf("%s: Lean %q, want %q", row.label, got, row.Want)
		}
	}
	log.Printf("%d independent reader-init fixtures rejected %d altered outcomes", len(rows), len(rows))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
