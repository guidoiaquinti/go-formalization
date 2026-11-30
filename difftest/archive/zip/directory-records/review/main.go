package main

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode, Err, Present, Count int
	Offset                    int64
	Data                      []byte
	Want                      string
}

func main() {
	end := make([]byte, 44)
	copy(end, []byte{'P', 'K', 5, 6})
	copy(end[22:], []byte{'P', 'K', 5, 6})
	truncated := bytes.Clone(end)
	truncated[42] = 1
	locator := make([]byte, 20)
	copy(locator, []byte{'P', 'K', 6, 7})
	binary.LittleEndian.PutUint64(locator[8:], math.MaxUint64-1)
	locator[16] = 1
	multi := bytes.Clone(locator)
	multi[16] = 2
	directory := make([]byte, 56)
	copy(directory, []byte{'P', 'K', 6, 6})
	directory[16], directory[20] = 7, 8
	directory[24], directory[32], directory[40], directory[48] = 9, 10, 11, 12
	rows := []fixture{
		{Mode: 0, Data: end, Want: "22"},
		{Mode: 0, Data: truncated, Want: "-1"},
		{Mode: 1, Offset: 19, Data: locator, Want: "skip|-1|0"},
		{Mode: 1, Offset: 20, Data: locator, Count: 0, Want: "20:0|-2|0"},
		{Mode: 1, Offset: 23, Data: multi, Count: 20, Want: "20:3|-1|0"},
		{Mode: 1, Offset: math.MinInt64, Err: 2, Want: "20:9223372036854775788|-1|2"},
		{Mode: 2, Offset: 19, Present: 1, Data: directory, Count: 1, Want: "56:19|7:8:9:10:11:12:19:original"},
		{Mode: 2, Offset: 19, Present: 1, Data: directory, Count: 56, Err: 3, Want: "56:19|error:3"},
		{Mode: 2, Offset: 19, Data: directory, Count: 56, Want: "56:19|nil"},
		{Mode: 2, Offset: 19, Data: locator, Count: 20, Want: "56:19|format"},
	}
	var input bytes.Buffer
	file, err := os.CreateTemp("", "golean-zip-directory-records-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	for _, c := range rows {
		fmt.Fprint(&input, c.Mode, " ", c.Offset, " ", c.Err, " ", c.Present)
		for _, b := range c.Data {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
		must(encoder.Encode(c))
	}
	must(file.Close())
	results := check.LeanRows("godiff-zip-directory-records", len(rows), &input)
	for i, observed := range results {
		if observed != rows[i].Want {
			log.Fatalf("fixture %d: Lean got %q, want %q", i, observed, rows[i].Want)
		}
	}
	mutations := []struct {
		row   int
		wrong string
	}{
		{0, "0"},                                // scan forwards
		{1, "0"},                                // skip truncated newest candidate
		{3, "20:0|-1|0"},                        // reject a short count with nil error
		{4, "20:3|-2|0"},                        // accept multiple disks
		{5, "skip|-1|0"},                        // perform nonwrapping subtraction
		{6, "56:19|7:8:9:10:11:12:0:"},          // overwrite comment
		{7, "56:19|7:8:9:10:11:12:19:original"}, // ignore read error
		{9, "56:19|nil"},                        // dereference before signature check
	}
	for _, m := range mutations {
		if results[m.row] == m.wrong {
			log.Fatalf("fixture %d accepted altered observation %q", m.row, m.wrong)
		}
	}
	must(os.Setenv("GOLEAN_ZIP_DIRECTORY_RECORDS", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanDirectoryRecords",
		"difftest/archive/zip/directory-records/testdata/records_test.go"))
	fmt.Printf("ZIP directory records: %d fixed Go and Lean fixtures rejected %d altered outputs\n", len(rows), len(mutations))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
