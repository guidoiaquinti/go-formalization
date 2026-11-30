package main

import (
	"bytes"
	"compress/flate"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Writer, Pool, ResetFailure int
	Data                       []byte
	Want                       string
}

func main() {
	data := levelWitness()
	level5 := compress(data, 5)
	if bytes.Equal(level5, compress(data, 1)) || bytes.Equal(level5, compress(data, 6)) {
		log.Fatal("payload does not distinguish level 5 from levels 1 and 6")
	}
	rows := []struct {
		fixture
		wrong string
	}{
		{fixture{0, 2, 1, []byte("new source\x00\xff"), "true:1"}, "false:0"},
		{fixture{0, 2, 0, []byte("updated"), "true:1"}, "true:0"},
		{fixture{0, 1, 0, []byte("fresh compressed reader"), "false:0"}, "true:1"},
		{fixture{1, 0, 0, data, "false:5"}, "false:6"},
		{fixture{1, 1, 0, data, "false:5"}, "false:1"},
		{fixture{1, 2, 0, data, "true:0"}, "false:5"},
	}
	f, err := os.CreateTemp("", "golean-zip-flate-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, row := range rows {
		must(enc.Encode(row.fixture))
		matching := 0
		if row.Pool == 2 {
			matching = 1
		}
		fmt.Fprintln(&input, row.Writer, matching, row.ResetFailure)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_ZIP_FLATE_CONSTRUCTORS", f.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanFlatePoolConstructors",
		"difftest/archive/zip/flate-pool-constructors/testdata/pool_test.go"))
	for i, got := range check.LeanRows("godiff-zip-flate-pool-constructors", len(rows), &input) {
		if got != rows[i].Want || got == rows[i].wrong {
			log.Fatalf("row %d: got %q, want %q, alternative %q", i, got, rows[i].Want, rows[i].wrong)
		}
	}
	log.Printf("%d independent cases rejected %d altered constructor outcomes", len(rows), len(rows))
}

func levelWitness() []byte {
	rng := rand.New(rand.NewSource(1))
	var data []byte
	for range 1200 {
		count := 3 + rng.Intn(128)
		if len(data) > 512 && rng.Intn(3) != 0 {
			start := rng.Intn(len(data) - count)
			data = append(data, data[start:start+count]...)
		} else {
			for range count {
				data = append(data, byte('a'+rng.Intn(8)))
			}
		}
	}
	return data
}

func compress(data []byte, level int) []byte {
	var out bytes.Buffer
	writer, err := flate.NewWriter(&out, level)
	must(err)
	_, err = writer.Write(data)
	must(err)
	must(writer.Close())
	return out.Bytes()
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
