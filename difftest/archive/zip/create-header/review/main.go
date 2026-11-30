package main

import (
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
	Previous, Duplicate, Compressor, FailAt, NonUTF8 int
	Flags                                            uint16
	HasTime                                          bool
	Seconds                                          int64
	Name, Comment, Want                              string
}

func octets(data []byte) string {
	fields := make([]string, len(data))
	for i, b := range data {
		fields[i] = strconv.Itoa(int(b))
	}
	return strings.Join(fields, ",")
}

func header(nameLength uint16, flags, method uint16) string {
	raw := make([]byte, 30)
	binary.LittleEndian.PutUint32(raw, 0x04034b50)
	binary.LittleEndian.PutUint16(raw[4:], 20)
	binary.LittleEndian.PutUint16(raw[6:], flags)
	binary.LittleEndian.PutUint16(raw[8:], method)
	binary.LittleEndian.PutUint16(raw[26:], nameLength)
	return "1:30:" + octets(raw)
}

func main() {
	utc1980 := binary.LittleEndian.AppendUint32([]byte{0x55, 0x54, 5, 0, 1}, 315532800)
	directoryWrite := header(2, 0, 0) + ";2:2:;3:0:;4:0:"
	rows := []struct {
		label string
		fixture
		wrong string
	}{
		{"missing compressor after mutation", fixture{Name: "x", Want: "6:false:0:0:0|20:20:8:99:0:0:0:0:0:0:0||"},
			"6:false:0:0:0|0:0:0:99:0:0:0:0:0:0:0||"},
		{"constructor error sees UTF8 flag", fixture{Name: "é", Compressor: 2, Want: "7:false:0:0:1|20:20:2056:99:0:0:0:0:0:0:0||"},
			"7:false:0:0:1|20:20:8:99:0:0:0:0:0:0:0||"},
		{"explicit byte encoding clears UTF8", fixture{Name: "é", Compressor: 2, Flags: 2048, NonUTF8: 1, Want: "7:false:0:0:1|20:20:8:99:0:0:0:0:0:0:0||"},
			"7:false:0:0:1|20:20:2056:99:0:0:0:0:0:0:0||"},
		{"previous failure precedes duplicate", fixture{Name: "x", Previous: 3, Duplicate: 1, Want: "4:false:0:1:0|0:0:0:99:0:0:0:0:0:0:0||"},
			"5:false:0:1:0|0:0:0:99:0:0:0:0:0:0:0||"},
		{"duplicate before mutation", fixture{Name: "x", Duplicate: 1, Want: "5:false:0:0:0|0:0:0:99:0:0:0:0:0:0:0||"},
			"5:false:0:0:0|20:20:8:99:0:0:0:0:0:0:0||"},
		{"directory ignores absent compressor", fixture{Name: "d/", Want: "0:true:1:0:0|20:20:0:0:0:0:0:0:0:0:0||" + directoryWrite},
			"6:false:0:0:0|20:20:8:99:0:0:0:0:0:0:0||"},
		{"header sink failure retains directory entry", fixture{Name: "x", Compressor: 1, FailAt: 1, Want: "3:true:0:0:1|20:20:8:99:0:0:0:0:0:0:0||" + header(1, 8, 99)},
			"3:false:0:0:1|20:20:8:99:0:0:0:0:0:0:0||" + header(1, 8, 99)},
		{"timezone extra added before compressor error", fixture{Name: "x", HasTime: true, Seconds: 315532800, Want: "6:false:0:0:0|20:20:8:99:33:0:9:0:0:0:0|" + octets(utc1980) + "|"},
			"6:false:0:0:0|20:20:8:99:33:0:0:0:0:0:0||"},
	}
	file, err := os.CreateTemp("", "golean-zip-create-header-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input strings.Builder
	for _, row := range rows {
		must(enc.Encode(row.fixture))
		has := 0
		if row.HasTime {
			has = 1
		}
		fmt.Fprintf(&input, "%d %d %d %d %d 0 0 0 0 %d 99 0 0 0 0 0 0 %d %d 1980 1 1 0 0 0 -2",
			row.Previous, row.Duplicate, row.Compressor, row.FailAt, row.NonUTF8, row.Flags, has, row.Seconds)
		for _, b := range []byte(row.Name) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprint(&input, " -2")
		for _, b := range []byte(row.Comment) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIP_CREATE_HEADER", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanCreateHeader", "difftest/archive/zip/create-header/testdata/create_test.go"))
	for i, got := range check.LeanRows("godiff-zip-create-header", len(rows), strings.NewReader(input.String())) {
		row := rows[i]
		if got != row.Want || got == row.wrong {
			log.Fatalf("%s: Lean %q, want %q", row.label, got, row.Want)
		}
	}
	log.Printf("%d independent header receipts rejected %d altered outcomes", len(rows), len(rows))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
