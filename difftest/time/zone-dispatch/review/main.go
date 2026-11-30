package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode               int
	Source, Name, Want string
}

func wired(text string) string {
	encoded := make([]string, len(text))
	for i, b := range []byte(text) {
		encoded[i] = strconv.Itoa(int(b))
	}
	return strings.Join(encoded, ",")
}

func main() {
	fileRoute := func(path string) string { return "file|" + wired(path) }
	route := func(kind, source, name string) string { return kind + "|" + wired(source) + "|" + wired(name) }
	rows := []fixture{
		{0, "", "Zone", fileRoute("Zone")},
		{0, ".zip", "Zone", fileRoute(".zip/Zone")},
		{0, "upper.ZIP", "Zone", fileRoute("upper.ZIP/Zone")},
		{0, "zones.zip", "Compressed", route("zip", "zones.zip", "Compressed")},
		{0, "prefixtzdata", "Other", fileRoute("prefixtzdata/Other")},
		{1, "prefixtzdata", "Other", route("tzdata", "prefixtzdata", "Other")},
		{1, "tzdata", "Zone", route("tzdata", "tzdata", "Zone")},
		{1, "upperTZDATA", "Zone", fileRoute("upperTZDATA/Zone")},
		{1, "tzdata.zip", "Sub/Zone", route("zip", "tzdata.zip", "Sub/Zone")},
	}
	var input bytes.Buffer
	file, err := os.CreateTemp("", "golean-zone-dispatch-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	for _, c := range rows {
		fmt.Fprint(&input, c.Mode, " ", len(c.Source))
		for _, b := range []byte(c.Source + c.Name) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
		must(encoder.Encode(c))
	}
	must(file.Close())
	results := check.LeanRows("godiff-time-zone-dispatch", len(rows), &input)
	for i, got := range results {
		if got != rows[i].Want {
			log.Fatalf("row %d: Lean got %q, want %q", i, got, rows[i].Want)
		}
	}
	mutations := []struct {
		row   int
		wrong string
	}{
		{0, fileRoute("/Zone")},
		{1, route("zip", ".zip", "Zone")},
		{2, route("zip", "upper.ZIP", "Zone")},
		{4, route("tzdata", "prefixtzdata", "Other")},
		{5, fileRoute("prefixtzdata/Other")},
		{6, route("tzdata", "Zone", "tzdata")},
		{7, route("tzdata", "upperTZDATA", "Zone")},
		{8, route("tzdata", "tzdata.zip", "Sub/Zone")},
	}
	for _, m := range mutations {
		if results[m.row] == m.wrong {
			log.Fatalf("row %d accepted altered dispatch %q", m.row, m.wrong)
		}
	}
	must(os.Setenv("GOLEAN_TIME_ZONE_DISPATCH", file.Name()))
	const data = "difftest/time/zone-dispatch/testdata/"
	must(check.TestInPackage("time", "TestGoLeanZoneDispatch", data+"export_test.go", data+"dispatch_test.go"))
	fmt.Printf("Time timezone dispatch: %d fixed Go and Lean fixtures rejected %d altered routes\n", len(rows), len(mutations))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
