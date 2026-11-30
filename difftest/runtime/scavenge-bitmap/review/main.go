package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"io"
	"log"
	"math"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode                      int
	Word, Search, Least, Hint uint64
	Allocated, Scavenged      [8]uint64
}

type witness struct {
	fixture
	literal              string
	start, end, runStart uint64
}

func main() {
	rows := []witness{
		{fixture: fixture{Word: 1<<4 | 1<<11 | 1<<63, Least: 4}, literal: "17293822569102708720"},
		{fixture: fixture{Word: 1<<63 | 7, Least: 1}, literal: "9223372036854775815"},
		{fixture: fixture{Word: 1 << 31, Least: 64}, literal: "18446744073709551615"},
		{fixture: fixture{Least: 8}, literal: "0"},
		{fixture: fixture{Least: 5}, literal: "bad m value"},
		{fixture: fixture{Mode: 1, Search: 127, Least: 8, Hint: 24}, start: 104, end: 128},
		{fixture: fixture{Mode: 1, Search: 127, Least: 8, Hint: 24, Allocated: [8]uint64{0, 0xffff000000000000}}, start: 88, end: 112},
		{fixture: fixture{Mode: 1, Search: 127, Least: 8, Hint: 24, Scavenged: [8]uint64{0, 1 << 24}}, start: 104, end: 128, runStart: 96},
		{fixture: fixture{Mode: 1, Search: 128, Least: 8, Hint: 9, Allocated: [8]uint64{0, 0, math.MaxUint64}, Scavenged: [8]uint64{0, 1 << 63}}, start: 104, end: 120},
		{fixture: fixture{Mode: 1, Search: 63, Least: 8, Hint: math.MaxUint64}, start: 64, end: 64},
		{fixture: fixture{Mode: 1, Search: 0, Least: 64, Scavenged: [8]uint64{1}}, literal: "0:0"},
		{fixture: fixture{Mode: 1, Least: 6}, literal: "min must be a non-zero power of 2"},
		{fixture: fixture{Mode: 1, Least: 256}, literal: "min too large"},
	}
	f, err := os.CreateTemp("", "golean-scavenge-review-input-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	for _, r := range rows {
		must(enc.Encode(r.fixture))
	}
	must(f.Close())
	results, err := os.CreateTemp("", "golean-scavenge-review-output-*.gob")
	must(err)
	defer os.Remove(results.Name())
	must(results.Close())
	must(os.Setenv("GOLEAN_SCAVENGE_INPUT", f.Name()))
	must(os.Setenv("GOLEAN_SCAVENGE_OUTPUT", results.Name()))
	const dir = "difftest/runtime/scavenge-bitmap/"
	must(check.TestInPackage("runtime", "TestGoLeanScavengeBitmapIndependent", dir+"testdata/export_test.go", dir+"testdata/scavenge_test.go", dir+"review/testdata/scavenge_test.go"))
	out, err := os.Open(results.Name())
	must(err)
	defer out.Close()
	dec := gob.NewDecoder(out)
	var wire bytes.Buffer
	var wants []string
	var activeHuge uint64
	for i, r := range rows {
		var observed struct {
			Case   fixture
			Huge   uint64
			Result string
		}
		must(dec.Decode(&observed))
		if i == 0 {
			activeHuge = observed.Huge
		}
		if observed.Case != r.fixture || observed.Huge != activeHuge {
			log.Fatalf("native receipt %d changed fixture or active huge count", i)
		}
		want := nativeExpected(r, activeHuge)
		if observed.Result != want {
			log.Fatalf("native receipt %d for huge count %d: got %q, want %q", i, activeHuge, observed.Result, want)
		}
		writeWire(&wire, r.fixture, activeHuge)
		wants = append(wants, want)
	}
	if err := dec.Decode(nil); err != io.EOF {
		log.Fatal("extra native receipts")
	}
	// Explicitly exercise both huge-page guards and the growth branch in Lean.
	for i, want := range []string{"64:64", "88:24", "104:24"} {
		writeWire(&wire, rows[5+i].fixture, 64)
		wants = append(wants, want)
	}
	literals := map[int]string{
		0:  "9223372036854777872",
		4:  "0",
		9:  "56:8",
		10: "0:64",
		12: "min must be a non-zero power of 2",
		13: "104:24",
		14: "64:48",
		15: "64:64",
	}
	for i, result := range check.LeanRows("godiff-runtime-scavenge-bitmap", len(wants), &wire) {
		if result != wants[i] || literals[i] != "" && result == literals[i] {
			log.Fatalf("row %d: got %q, want %q, alternative %q", i, result, wants[i], literals[i])
		}
	}
	log.Printf("%d native cases with huge count %d, %d Lean cases and %d alternative receipts", len(rows), activeHuge, len(wants), len(literals))
}

func nativeExpected(r witness, huge uint64) string {
	if r.literal != "" {
		return r.literal
	}
	start := r.start
	if huge != 0 {
		for page := uint64(0); page < start; page += huge {
			if start < page+huge && page >= r.runStart && page+huge <= r.end {
				start = page
				break
			}
		}
	}
	return fmt.Sprintf("%d:%d", start, r.end-start)
}

func writeWire(out *bytes.Buffer, r fixture, huge uint64) {
	if r.Mode == 0 {
		fmt.Fprintln(out, 0, r.Word, r.Least)
		return
	}
	fmt.Fprint(out, 1, " ", r.Search, " ", r.Least, " ", r.Hint, " ", huge)
	for _, words := range [][8]uint64{r.Allocated, r.Scavenged} {
		for _, word := range words {
			fmt.Fprint(out, " ", word)
		}
	}
	fmt.Fprintln(out)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
