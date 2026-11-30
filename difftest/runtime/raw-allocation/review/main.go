package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Size             int
	Scratch, Header  bool
	ByteCap, RuneCap int
	Want             string
}

func main() {
	cases := []struct {
		fixture
		wrong string
	}{
		{fixture{0, false, false, 0, 0, "0:0:0:false:false|0:0:0:false:false|0:0:0|0:0:0|nil"}, "0:0:0:true:false|0:0:0:false:false|0:0:0|0:0:0|nil"},
		{fixture{1, true, true, 8, 2, "1:1:1:true:false|1:1:32:true:true|1:8:7|1:2:4|1:1"}, "1:1:8:true:false|1:1:32:true:true|1:8:7|1:2:4|1:1"},
		{fixture{9, false, true, 16, 12, "9:9:9:true:false|9:9:9:true:false|9:16:7|9:12:12|1:9"}, "9:9:9:true:false|9:9:9:true:false|9:16:0|9:12:0|1:9"},
		{fixture{31, true, true, 32, 32, "31:31:31:true:false|31:31:32:true:true|31:32:1|31:32:4|1:31"}, "31:31:31:true:false|31:31:32:true:true|31:32:1|31:32:1|1:31"},
		{fixture{32, true, false, 32, 32, "32:32:32:true:false|32:32:32:true:true|32:32:0|32:32:0|nil"}, "32:32:32:true:false|32:32:32:true:false|32:32:0|32:32:0|nil"},
		{fixture{33, true, true, 48, 36, "33:33:33:true:false|33:33:33:true:false|33:48:15|33:36:12|1:33"}, "33:33:33:true:false|33:33:32:true:true|33:48:15|33:36:12|1:33"},
		{fixture{0, false, true, 0, 0, "0:0:0:false:false|0:0:0:false:false|0:0:0|0:0:0|1:0"}, "0:0:0:false:false|0:0:0:false:false|0:0:0|0:0:0|nil"},
	}
	f, err := os.CreateTemp("", "golean-raw-allocation-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, r := range cases {
		must(enc.Encode(r.fixture))
		fmt.Fprintln(&input, r.Size, bit(r.Scratch), r.ByteCap, r.RuneCap, bit(r.Header))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_RAW_ALLOCATION", f.Name()))
	must(os.Setenv("GOLEAN_RUNTIME_RAW_ALLOCATION_COUNT", strconv.Itoa(len(cases))))
	const base = "difftest/runtime/raw-allocation/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanRawAllocation", base+"export_test.go", base+"allocation_test.go"))
	for i, got := range check.LeanRows("godiff-runtime-raw-allocation", len(cases), &input) {
		if r := cases[i]; got != r.Want || got == r.wrong {
			log.Fatalf("row %d got %q, want %q, reject %q", i, got, r.Want, r.wrong)
		}
	}
	fmt.Printf("%d pinned raw allocation controls rejected %d altered outcomes\n", len(cases), len(cases))
}

func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
