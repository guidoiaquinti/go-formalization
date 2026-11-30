package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Growth, NoScan      bool
	Size                uint64
	Requested, Capacity int64
	Want                string
}

func main() {
	rows := []struct {
		fixture
		wrong string
	}{
		{fixture{Size: 512, Want: "512"}, "568"},
		{fixture{Size: 513, Want: "568"}, "576"},
		{fixture{Size: 513, NoScan: true, Want: "576"}, "568"},
		{fixture{Size: 32760, Want: "32760"}, "32768"},
		{fixture{Size: 32761, Want: "32768"}, "32760"},
		{fixture{Size: 40961, Want: "49152"}, "40960"},
		{fixture{Size: math.MaxUint64 - 8191, Want: "18446744073709543424"}, "0"},
		{fixture{Size: math.MaxUint64 - 8190, Want: "18446744073709543425"}, "0"},
		{fixture{Growth: true, Requested: 256, Capacity: 255, Want: "510"}, "511"},
		{fixture{Growth: true, Requested: 512, Capacity: 256, Want: "512"}, "513"},
		{fixture{Growth: true, Requested: 514, Capacity: 257, Want: "833"}, "514"},
		{fixture{Growth: true, Requested: 515, Capacity: 257, Want: "515"}, "833"},
		{fixture{Growth: true, Requested: 1024, Capacity: 512, Want: "1232"}, "1024"},
		{fixture{Growth: true, Requested: math.MaxInt64 - 1, Capacity: math.MaxInt64 / 2, Want: "9223372036854775806"}, "0"},
		{fixture{Growth: true, Requested: math.MaxInt64/2 + 2, Capacity: math.MaxInt64/2 + 1, Want: "4611686018427387905"}, "5764607523034235072"},
	}
	f, err := os.CreateTemp("", "golean-slice-capacity-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r.fixture))
		if r.Growth {
			fmt.Fprintln(&input, 1, r.Requested, r.Capacity)
		} else {
			noscan := 0
			if r.NoScan {
				noscan = 1
			}
			fmt.Fprintln(&input, 0, r.Size, noscan)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_SLICE_CAPACITY", f.Name()))
	must(os.Setenv("GOLEAN_RUNTIME_SLICE_CAPACITY_COUNT", strconv.Itoa(len(rows))))
	const base = "difftest/runtime/slice-capacity/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanSliceCapacity", base+"export_test.go", base+"capacity_test.go"))
	for i, got := range check.LeanRows("godiff-runtime-slice-capacity", len(rows), &input) {
		if r := rows[i]; got != r.Want || got == r.wrong {
			log.Fatalf("row %d got %q, want %q, reject %q", i, got, r.Want, r.wrong)
		}
	}
	fmt.Printf("%d pinned capacity controls rejected %d altered outcomes\n", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
