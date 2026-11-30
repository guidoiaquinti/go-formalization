package main

import (
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Name string
	Data []byte
	Want string
}

func header(version byte, counts ...uint32) []byte {
	data := make([]byte, 44)
	copy(data, "TZif")
	data[4] = version
	for i, count := range counts {
		binary.BigEndian.PutUint32(data[20+4*i:], count)
	}
	return data
}

func fixedZone(name string, offset int32, tail string) []byte {
	data := header(0, 0, 0, 0, 0, 1, uint32(len(name)+1))
	data = binary.BigEndian.AppendUint32(data, uint32(offset))
	data = append(data, 0, 0)
	data = append(data, name...)
	data = append(data, 0)
	return append(data, tail...)
}

func signedTransition64(index byte) []byte {
	// The second header's magic is skipped by the pinned implementation.
	// It still reads the second counts and the 64-bit transition payload.
	second := header('2', 1, 2, 0, 2, 1, 2)
	copy(second, "omit")
	data := append(header('2', 0, 0, 0, 0, 0, 0), second...)
	first := int64(-4294967297)
	data = binary.BigEndian.AppendUint64(data, uint64(first))
	data = binary.BigEndian.AppendUint64(data, 946684801)
	data = append(data, index, 0)
	offset := int32(-123)
	data = binary.BigEndian.AppendUint32(data, uint32(offset))
	return append(data, 3, 0, 'X', 0, 0, 2, 7)
}

func main() {
	const alpha = "-9223372036854775808"
	const omega = "9223372036854775807"
	cases := []struct {
		fixture
		altered string
	}{
		{fixture{"C", signedTransition64(0), "67|-123:1:88|-4294967297:0:0:1;946684801:0:1:0||-4294967297:946684801:0"}, "malformed"},
		{fixture{"C", signedTransition64(0), "67|-123:1:88|-4294967297:0:0:1;946684801:0:1:0||-4294967297:946684801:0"}, "67|-123:1:88|-1:0:0:1;946684801:0:1:0||-1:946684801:0"},
		{fixture{"C", signedTransition64(1), "malformed"}, "67|-123:1:88|-4294967297:0:0:1;946684801:0:1:0||-4294967297:946684801:0"},
		{fixture{"C", fixedZone("UTC", 0, "\nUTC0\n"), "67|0:0:85,84,67|" + alpha + ":0:0:0|85,84,67,48|" + alpha + ":" + omega + ":0"}, "67|0:0:85,84,67|" + alpha + ":0:0:0|85,84,67,48|" + alpha + ":" + omega + ":new:0:0:85,84,67"},
		{fixture{"C", fixedZone("X", 1, "\nUTC0\n"), "67|1:0:88|" + alpha + ":0:0:0|85,84,67,48|" + alpha + ":" + omega + ":new:0:0:85,84,67"}, "67|1:0:88|" + alpha + ":0:0:0|85,84,67,48|" + alpha + ":" + omega + ":0"},
	}
	file, err := os.CreateTemp("", "go-lean-tzif-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input strings.Builder
	for _, c := range cases {
		fmt.Fprint(&input, "946684800 1 67")
		for _, b := range c.Data {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c.fixture))
	}
	must(file.Close())
	for i, got := range check.LeanRows("godiff-time-tzif", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, cases[i].Want)
		}
		if got == cases[i].altered {
			log.Fatalf("fixture %d: altered observation survived", i)
		}
	}
	must(os.Setenv("GOLEAN_TIME_TZIF", file.Name()))
	must(check.TestInPackage("time", "TestGoLeanTZif",
		"difftest/time/tzif/testdata/export_test.go", "difftest/time/tzif/testdata/tzif_test.go"))
	fmt.Printf("passed %d fixed TZif controls and rejected %d altered observations\n", len(cases), len(cases))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
