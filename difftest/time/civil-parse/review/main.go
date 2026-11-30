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
	Kind, Offset int
	Value, Want  string
}

func result(wall, seconds int64, identity, offset int) string {
	return fmt.Sprintf("%d,%d,%d,%d", wall, uint64(seconds), identity, offset)
}

func same(outcome string) string {
	return strings.Join([]string{outcome, outcome, outcome}, "|")
}

func localVariants(wall, civilSeconds int64) string {
	return strings.Join([]string{
		result(wall, civilSeconds, 0, 0),
		result(wall, civilSeconds-3600, 2, 3600),
		result(wall, civilSeconds+1234, 4, -1234),
	}, "|")
}

func main() {
	const epochSeconds = 62135596800
	const yearZero = -366 * 86400
	bad := same("bad")
	rows := []fixture{
		{0, 3600, "1970-01-01", localVariants(0, epochSeconds)},
		{0, 3600, "1900-02-29", bad},
		{0, 3600, "2000-02-29", localVariants(0, 63087379200)},
		{1, 3600, "00:00:01,1000000009", localVariants(100000000, yearZero+1)},
		{1, 3600, "23:59:60", bad},
		{2, 3600, "1970-01-01 00:00:01", localVariants(0, epochSeconds+1)},
		{2, 3600, "1970-01-01 24:00:00", bad},
		{3, 3600, "00:00:00 PM", localVariants(0, yearZero+43200)},
		{3, 3600, "12:00:00 AM", localVariants(0, yearZero)},
		{3, 3600, "13:00:00 AM", bad},
		{4, 3600, "1970-01-01 00:00:00 UTC", same(result(0, epochSeconds, 0, 0))},
		{4, 3600, "1970-01-01 00:00:00 TST", same(result(0, epochSeconds-3600, 2, 3600))},
		{4, 3600, "1970-01-01 00:00:00 ABC", same(result(0, epochSeconds, 3, 0))},
		{4, 3600, "1970-01-01 00:00:00 TST!", bad},
		{5, -86340, "1970-01-01 00:00:00 -23:59", same(result(0, epochSeconds+86340, 2, -86340))},
		{5, 3600, "1970-01-01 00:00:00 -23:59", same(result(0, epochSeconds+86340, 3, -86340))},
		{5, 0, "1970-01-01 00:00:00 -00:00", same(result(0, epochSeconds, 2, 0))},
		{5, 0, "1970-01-01 00:00:00 +01:00x", bad},
	}
	f, err := os.CreateTemp("", "golean-review-civil-parse-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, row := range rows {
		must(enc.Encode(row))
		fmt.Fprint(&input, strconv.IntSize, " ", row.Kind, " ", row.Offset)
		for _, b := range []byte(row.Value) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_CIVIL_PARSE", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanCivilParse", "difftest/time/civil-parse/testdata/export_test.go", "difftest/time/civil-parse/testdata/civil_test.go"))
	var failures [3]int
	for i, got := range check.LeanRows("godiff-time-civil-parse", len(rows), &input) {
		fields, want := strings.Split(got, "|"), strings.Split(rows[i].Want, "|")
		if len(fields) != len(failures) {
			log.Fatalf("row %d got %d fields", i, len(fields))
		}
		for j := range fields {
			if fields[j] != want[j] {
				failures[j]++
				fmt.Printf("row %d field %d: got %s, want %s\n", i, j, fields[j], want[j])
			}
		}
	}
	fmt.Printf("%d literal civil parse cases, mismatches per declaration %v\n", len(rows), failures)
	if failures != [3]int{} {
		os.Exit(1)
	}
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
