package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Raw  []byte
	Want string
}

func octets(s string) string {
	asText := make([]string, len(s))
	for i := range asText {
		asText[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(asText, ",")
}

func main() {
	regular := runtime.GOOS != "android" && runtime.GOOS != "ios"
	cases := []struct {
		raw  string
		dots bool
		path string
	}{
		{"", false, ""},
		{".", false, "./lib/time/zoneinfo.zip"},
		{"a.b.c", false, "a.b.c/lib/time/zoneinfo.zip"},
		{"edition..draft", true, "edition..draft/lib/time/zoneinfo.zip"},
		{"suffix...", true, "suffix.../lib/time/zoneinfo.zip"},
		{"root/", false, "root//lib/time/zoneinfo.zip"},
		{"root\x00\xff", false, "root\x00\xff/lib/time/zoneinfo.zip"},
	}
	file, err := os.CreateTemp("", "zone-source-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	var wants []string
	for _, c := range cases {
		flag, path := 0, "-"
		if regular {
			flag, path = 1, "none"
			if c.path != "" {
				path = "some:" + octets(c.path)
			}
		}
		fmt.Fprint(&input, flag)
		for _, b := range []byte(c.raw) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
		want := fmt.Sprintf("%t|%s", c.dots, path)
		wants = append(wants, want)
		must(enc.Encode(fixture{[]byte(c.raw), want}))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_TIME_ZONE_SOURCE", file.Name()))
	must(check.TestInPackage("time", "TestGoLeanZoneSource", "difftest/time/zone-source/testdata/export_test.go", "difftest/time/zone-source/testdata/source_test.go"))
	rows := check.LeanRows("godiff-time-zone-source", len(cases), &input)
	for i, got := range rows {
		if got != wants[i] {
			log.Fatalf("row %d: got %q want %q", i, got, wants[i])
		}
	}
	type mutant struct {
		row, column int
		wrong       string
	}
	mutations := []mutant{{1, 0, "true"}, {2, 0, "true"}, {3, 0, "false"}, {4, 0, "false"}}
	if regular {
		mutations = append(mutations, mutant{0, 1, "some:" + octets("/lib/time/zoneinfo.zip")},
			mutant{5, 1, "some:" + octets("root/lib/time/zoneinfo.zip")},
			mutant{6, 1, "some:" + octets("root\x00\xef\xbf\xbd/lib/time/zoneinfo.zip")})
	}
	for _, m := range mutations {
		if strings.Split(rows[m.row], "|")[m.column] == m.wrong {
			log.Fatalf("row %d column %d accepted mutant", m.row, m.column)
		}
	}
	fmt.Printf("Seven pinned Go and Lean fixtures reject %d incorrect string observations.\n", len(mutations))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
