package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Query  [3]int
	Fields [5]int
	Zones  [][3]int
	Want   string
}

func main() {
	rows := []fixture{
		{[3]int{1, 3600, 0}, [5]int{1, 2, 3, 0, 4}, [][3]int{{1, 3600, 1}, {1, 3600, 0}, {1, 3600, 0}},
			"1|65:false|65,0,66:true|255,65:false|:false|85,84,67:false"},
		{[3]int{2, 0, 0}, [5]int{0, 0, 0, 0, 0}, nil,
			"-1|:false|:false|:false|:false|:false"},
		{[3]int{3, math.MinInt, 1}, [5]int{3, 3, 3, 3, 3}, [][3]int{{3, math.MaxInt, 1}, {2, math.MinInt, 1}, {3, math.MinInt, 1}},
			"2|255,65:false|255,65:true|255,65:false|255,65:true|255,65:false"},
		{[3]int{2, -1, 0}, [5]int{4, 1, 2, 1, 3}, [][3]int{{2, 0, 0}, {1, -1, 0}, {2, -1, 1}},
			"-1|85,84,67:false|65:true|65,0,66:false|65:true|255,65:false"},
	}
	f, err := os.CreateTemp("", "golean-time-zone-review-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range rows {
		must(enc.Encode(c))
		fmt.Fprint(&input, c.Query[0], " ", c.Query[1], " ", c.Query[2])
		for _, id := range c.Fields {
			fmt.Fprint(&input, " ", id)
		}
		for _, z := range c.Zones {
			fmt.Fprint(&input, " ", z[0], " ", z[1], " ", z[2])
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	got := check.LeanRows("godiff-time-zone-utilities", len(rows), &input)
	for i, actual := range got {
		if actual != rows[i].Want {
			log.Fatalf("row %d got %q expected %q", i, actual, rows[i].Want)
		}
	}
	mutants := []struct {
		row, field int
		wrong      string
	}{
		{0, 0, "0"},            // ignore daylight flag
		{0, 0, "2"},            // prefer the last matching entry
		{2, 0, "0"},            // ignore signed offset
		{2, 2, "255,65:false"}, // keep the value backing
		{2, 3, "255,65:true"},  // clone layout element
		{2, 4, "255,65:false"}, // keep the value-element backing
	}
	for i, m := range mutants {
		if strings.Split(got[m.row], "|")[m.field] == m.wrong {
			log.Fatalf("accepted mutant %d", i)
		}
	}
	must(os.Setenv("GOLEAN_TIME_ZONE_UTILITIES", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanZoneUtilities", "difftest/time/zone-utilities/testdata/export_test.go", "difftest/time/zone-utilities/testdata/utilities_test.go"))
	fmt.Printf("time zone utility review: %d pinned Go/Lean cases and %d mutants rejected\n", len(rows), len(mutants))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
