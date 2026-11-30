package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"runtime"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Address, Index, Offset uint64
	Want                   string
}

func main() {
	cases := []fixture{
		{4194303, 8191, 0, "0 34355544064 511 0 8191 0 549688705024 0 8191"},
		{4194304, 8192, 0, "1 34359738368 0 1 0 0 549755813888 0 8192"},
		{67108863, 4398046511105, 0, "15 4194304 511 536870912 1 0 67108864 0 4398046511105"},
		{67108864, 274877906961, 0, "16 1152921504678150144 0 33554432 17 1 1140850688 0 274877906961"},
		{^uint64(0), ^uint64(0), 0, "4398046511103 18446744073705357312 511 2251799813685247 8191 274877906943 18446744073642442752 0 18446744073709551615"},
		{8192, 1, 0, "0 4194304 1 0 1 0 67108864 0 1"},
		{18446603336221196287, 0, 0xffff800000000000, "4398046511103 18446603336221196288 511 0 0 274877906943 18446603336221196288 0 0"},
		{18446603336221196288, 1, 0xffff800000000000, "0 18446603336225390592 0 0 1 0 18446603336288305152 0 1"},
		{18446603336225390592, 8192, 0xffff800000000000, "1 18446603370580934656 0 1 0 0 18446603885977010176 0 8192"},
		{18446603336288305151, 4398046511105, 0xffff800000000000, "15 18446603336225390592 511 536870912 1 0 18446603336288305152 0 4398046511105"},
		{0, 274877906961, 0xffff800000000000, "33554432 1152780767189794816 0 33554432 17 2097152 18446603337362046976 0 274877906961"},
	}
	mutations := []struct {
		name       string
		row, field int
		value      string
	}{
		{"chunkIndex next chunk", 1, 0, "0"},
		{"chunkBase wrapping", 2, 1, "18446744073713745920"},
		{"chunkPageIndex in-chunk page", 2, 2, "8191"},
		{"chunkIdx.l1 high bits", 4, 3, "8191"},
		{"chunkIdx.l2 low bits", 1, 4, "8192"},
		{"arenaIndex first arena", 3, 5, "0"},
		{"arenaBase wrapping", 3, 6, "18446744074850402304"},
		{"arenaIdx.l1 one-level profile", 4, 7, "65535"},
		{"arenaIdx.l2 identity", 4, 8, "4194303"},
		{"chunkIndex nonzero origin", 7, 0, "4398012956672"},
		{"chunkBase nonzero origin", 7, 1, "4194304"},
		{"arenaIndex unsigned subtraction", 6, 5, "0"},
		{"arenaBase nonzero origin", 7, 6, "67108864"},
	}
	file, err := os.CreateTemp("", "go-lean-page-geometry-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input strings.Builder
	nativeOffset := uint64(0)
	if runtime.GOARCH == "amd64" {
		nativeOffset = 0xffff800000000000
	}
	nativeCases := 0
	for _, c := range cases {
		fmt.Fprintln(&input, c.Offset, c.Address, c.Index)
		if c.Offset == nativeOffset {
			must(enc.Encode(c))
			nativeCases++
		}
	}
	must(file.Close())
	rows := check.LeanRows("godiff-runtime-page-geometry", len(cases), strings.NewReader(input.String()))
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, cases[i].Want)
		}
	}
	must(os.Setenv("GOLEAN_PAGE_GEOMETRY_REVIEW", file.Name()))
	must(check.TestInPackage("runtime", "TestGoLeanPageGeometryReview",
		"difftest/runtime/page-geometry/testdata/export_test.go", "difftest/runtime/page-geometry/testdata/geometry_review_test.go"))
	for _, m := range mutations {
		parts := strings.Fields(rows[m.row])
		parts[m.field] = m.value
		if strings.Join(parts, " ") == cases[m.row].Want {
			log.Fatalf("altered observation survived: %s", m.name)
		}
	}
	fmt.Printf("passed %d Lean and %d native page geometry fixtures; rejected %d altered observations\n", len(cases), nativeCases, len(mutations))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
