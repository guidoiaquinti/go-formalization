package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"slices"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type entry struct {
	name    string
	payload []byte
	method  uint16
}

func archive(comment string, items ...entry) []byte {
	var result bytes.Buffer
	writer := zip.NewWriter(&result)
	must(writer.SetComment(comment))
	for _, item := range items {
		file, err := writer.CreateHeader(&zip.FileHeader{Name: item.name, Method: item.method, Extra: []byte{0xca, 0xfe, 0x02, 0x00, 0x11, 0x22}})
		must(err)
		_, err = file.Write(item.payload)
		must(err)
	}
	must(writer.Close())
	return result.Bytes()
}

type fixture struct {
	Present bool
	Name    string
	Archive []byte
	Want    string
}

func main() {
	first := entry{"Zone", []byte{1, 0, 255}, zip.Store}
	second := entry{"Zone", []byte{12, 23}, zip.Store}
	duplicate := archive("", first, second)
	empty := archive("", entry{"empty", nil, zip.Store})
	deflated := archive("", entry{"Zone", []byte("compressed"), zip.Deflate})
	badLocal := slices.Clone(duplicate)
	badLocal[0] = 0
	compressedBadLocal := slices.Clone(deflated)
	compressedBadLocal[0] = 0
	badCentralOffset := slices.Clone(duplicate)
	binary.LittleEndian.PutUint32(badCentralOffset[len(badCentralOffset)-6:], uint32(len(badCentralOffset)+10))
	commented := archive("comment", first)

	rows := []struct {
		name string
		fixture
		wrong string
	}{
		{"duplicate is first", fixture{true, "Zone", duplicate, "data:1,0,255"}, "data:12,23"},
		{"empty store returns a value", fixture{true, "empty", empty, "data:"}, "missing"},
		{"missing name", fixture{true, "zone", duplicate, "missing"}, "data:1,0,255"},
		{"missing file", fixture{false, "Zone", duplicate, "missing"}, "data:1,0,255"},
		{"unsupported precedes local validation", fixture{true, "Zone", compressedBadLocal, "compressed"}, "corrupt"},
		{"corrupt local signature", fixture{true, "Zone", badLocal, "corrupt"}, "data:1,0,255"},
		{"central offset past EOF", fixture{true, "Zone", badCentralOffset, "corrupt"}, "data:1,0,255"},
		{"EOCD checked at fixed offset", fixture{true, "Zone", commented, "corrupt"}, "data:1,0,255"},
	}
	file, err := os.CreateTemp("", "golean-time-zone-zip-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, row := range rows {
		must(enc.Encode(row.fixture))
		present := 0
		if row.Present {
			present = 1
		}
		fmt.Fprint(&input, present, " ", len(row.Name))
		for _, b := range []byte(row.Name) {
			fmt.Fprint(&input, " ", b)
		}
		for _, b := range row.Archive {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_TIME_ZONE_ZIP", file.Name()))
	must(check.TestInPackage("time", "TestGoLeanTimeZoneZip",
		"difftest/time/zone-zip/testdata/export_test.go", "difftest/time/zone-zip/testdata/zip_test.go"))
	for i, got := range check.LeanRows("godiff-time-zone-zip", len(rows), &input) {
		row := rows[i]
		if got != row.Want || got == row.wrong {
			log.Fatalf("%s: got %q, want %q, alternative %q", row.name, got, row.Want, row.wrong)
		}
	}
	log.Printf("%d independent ZIP cases rejected %d altered outcomes", len(rows), len(rows))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
