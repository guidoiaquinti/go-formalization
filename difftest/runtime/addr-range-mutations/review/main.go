package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"runtime"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Op                        int
	Base, Limit, X, Y, Offset uint64
	Want                      string
}

func main() {
	const amd uint64 = 0xffff800000000000
	rows := []struct {
		op          int
		x, y        uint64
		arm, amd    string
		alternative string
	}{
		{0, 0, 8, "8:18", "18446603336221196296:18446603336221196306", "3:18"},
		{0, 8, 30, "3:8", "18446603336221196291:18446603336221196296", "8:18"},
		{0, 0, 30, "0:0", "0:0", "3:18"},
		{0, 18, 25, "3:18", "18446603336221196291:18446603336221196306", "3:25"},
		{0, 0, 3, "3:18", "18446603336221196291:18446603336221196306", "0:18"},
		{0, 5, 16, "fatal", "fatal", "3:5"},
		{0, 3, 18, "0:0", "0:0", "3:18"},
		{1, 4, 8, "12:18:8:true", "18446603336221196300:18446603336221196306:18446603336221196296:true", "7:18:3:true"},
		{1, 11, 8, "3:18:0:false", "18446603336221196291:18446603336221196306:0:false", "19:18:8:true"},
		{1, 10, 8, "18:18:8:true", "18446603336221196306:18446603336221196306:18446603336221196296:true", "3:18:0:false"},
		{1, 0, 8, "8:18:8:true", "18446603336221196296:18446603336221196306:18446603336221196296:true", "3:18:3:true"},
		{1, math.MaxUint64, 8, "7:18:8:true", "18446603336221196295:18446603336221196306:18446603336221196296:true", "3:18:0:false"},
		{2, 4, 8, "3:8:8:true", "18446603336221196291:18446603336221196296:18446603336221196296:true", "3:16:16:true"},
		{2, 18, 8, "3:18:0:false", "18446603336221196291:18446603336221196306:0:false", "3:0:0:true"},
		{2, 19, 8, "3:18446744073709551608:18446744073709551608:true", "18446603336221196291:18446603336221196306:0:false", "3:18:0:false"},
		{2, 0, 8, "3:16:16:true", "18446603336221196291:18446603336221196304:18446603336221196304:true", "3:18:18:true"},
		{3, 2, 0, "0:0", "0:0", "3:2"},
		{3, 3, 0, "0:0", "0:0", "3:3"},
		{3, 8, 0, "3:8", "18446603336221196291:18446603336221196296", "3:9"},
		{3, 18, 0, "3:18", "18446603336221196291:18446603336221196306", "3:17"},
		{3, 19, 0, "3:18", "18446603336221196291:18446603336221196306", "3:19"},
	}
	f, err := os.CreateTemp("", "golean-addr-range-mutations-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var wire bytes.Buffer
	nativeOffset := uint64(0)
	if runtime.GOARCH == "amd64" {
		nativeOffset = amd
	}
	var wants []string
	for _, off := range []uint64{0, amd} {
		for _, r := range rows {
			want := r.arm
			if off == amd {
				want = r.amd
			}
			wants = append(wants, want)
			if off == nativeOffset {
				must(enc.Encode(fixture{r.op, 3, 18, r.x, r.y, off, want}))
			}
			fmt.Fprintln(&wire, r.op, off, 3, 18, r.x, r.y)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_ADDR_RANGE_MUTATIONS_REVIEW", f.Name()))
	const dir = "difftest/runtime/addr-range-mutations/"
	must(check.TestInPackage("runtime", "TestGoLeanAddrRangeMutationsIndependent", dir+"testdata/export_test.go", dir+"review/testdata/range_test.go"))
	for i, got := range check.LeanRows("godiff-runtime-addr-range-mutations", len(wants), &wire) {
		r := rows[i%len(rows)]
		alternative := r.alternative
		if i >= len(rows) && r.arm != r.amd {
			alternative = r.arm
		}
		if got != wants[i] || got == alternative {
			log.Fatalf("row %d: got %q, want %q, alternative %q", i, got, wants[i], alternative)
		}
	}
	log.Print("21 native and 42 Lean literal cases rejected 42 alternatives across both profiles")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
