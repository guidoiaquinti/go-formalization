package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode                                                     int
	Raw, InUse, Last, Gen, Flags, Current, Force, More, Less uint64
	Want                                                     string
}

func main() {
	cases := []struct {
		fixture
		column  int
		altered string
	}{
		{fixture{0, 18446744073709551615, 495, 495, 7, 171, 7, 0, 17, 495, "32982893039|65535:1023:4294967295:63|65535:1023:4294967295:63|32982893039|false|170|171|true|512:495:7:170|0:495:7:171"}, 8, "512:495:7:171"},
		{fixture{0, 0, 495, 496, 7, 129, 7, 0, 1, 0, "30164386287|0:0:0:0|0:0:0:0|30164386287|false|128|129|false|496:496:7:129|495:496:7:129"}, 7, "true"},
		{fixture{0, 9223372036854775808, 495, 496, 7, 129, 6, 0, 1, 0, "30164386287|0:0:2147483648:0|0:0:2147483648:0|30164386287|false|128|129|true|496:495:6:129|495:495:6:129"}, 7, "false"},
		{fixture{0, 4296015872, 496, 0, 1, 2, 0, 1, 0, 0, "4429185520|0:16:1:0|0:16:1:0|4429185520|true|2|3|false|496:496:0:2|496:496:0:3"}, 7, "true"},
		{fixture{0, 1311768467750121217, 496, 0, 1, 3, 0, 1, 16, 1, "4496294384|61185:973:305419896:42|61185:973:305419896:42|4496294384|false|2|3|true|512:496:0:2|495:496:0:3"}, 2, "61185:973:305419896:43"},
		{fixture{0, 0, 511, 1, 4294967295, 255, 0, 0, 1, 1, "18446744073642508799|0:0:0:0|0:0:0:0|18446744073642508799|false|254|255|false|512:511:0:254|510:511:0:255"}, 9, "510:1:0:255"},
		{fixture{0, 0, 512, 400, 3, 0, 3, 1, 0, 0, "12911116800|0:0:0:0|0:0:0:0|12911116800|true|0|1|false|512:400:3:0|512:400:3:1"}, 9, "512:400:3:0"},
		{fixture{0, 0, 0, 0, 0, 64, 0, 0, 0, 0, "4294967296|0:0:0:0|0:0:0:0|4294967296|true|64|65|false|0:0:0:64|0:0:0:65"}, 3, "0"},
		{fixture{Mode: 1, Want: "too many pages allocated in chunk?"}, 0, "returned"},
		{fixture{Mode: 2, Want: "allocated pages below zero?"}, 0, "returned"},
	}
	f, err := os.CreateTemp("", "go-lean-scav-data-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		c := c.fixture
		if c.Mode == 0 {
			fmt.Fprintln(&input, c.Mode, c.Raw, c.InUse, c.Last, c.Gen, c.Flags, c.Current, c.Force, c.More, c.Less)
		} else {
			fmt.Fprintln(&input, c.Mode)
		}
		must(enc.Encode(c))
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-runtime-scav-chunk-data", len(cases), strings.NewReader(input.String())) {
		c := cases[i]
		if got != c.Want || strings.Split(got, "|")[c.column] == c.altered {
			log.Fatalf("row %d: Lean %q, literal %q, altered field %q", i, got, c.Want, c.altered)
		}
	}
	must(os.Setenv("GOLEAN_SCAV_CHUNK_DATA_REVIEW", f.Name()))
	const dir = "difftest/runtime/scav-chunk-data/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanScavChunkDataReview", dir+"export_test.go", dir+"chunk_test.go", dir+"chunk_review_test.go"))
	fmt.Printf("passed %d literal scavenger states and rejected %d altered results\n", len(cases), len(cases))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
