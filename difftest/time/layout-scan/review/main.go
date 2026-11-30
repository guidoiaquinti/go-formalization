package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type chunk struct {
	prefix string
	code   int
	suffix string
}

type fixture struct {
	layout string
	want   chunk
	mutant *chunk
}

func main() {
	var rows []fixture
	for _, row := range []struct {
		token string
		code  int
	}{
		{"January", 257}, {"Jan", 258}, {"Monday", 261}, {"Mon", 262}, {"MST", 23},
		{"01", 260}, {"02", 265}, {"03", 1038}, {"04", 1040}, {"05", 1042}, {"06", 276}, {"002", 523},
		{"15", 1036}, {"1", 259}, {"2006", 275}, {"2", 263}, {"_2", 264}, {"__2", 522},
		{"3", 1037}, {"4", 1039}, {"5", 1041}, {"PM", 1045}, {"pm", 1046},
		{"-070000", 30}, {"-07:00:00", 33}, {"-0700", 29}, {"-07:00", 32}, {"-07", 31},
		{"Z070000", 25}, {"Z07:00:00", 28}, {"Z0700", 24}, {"Z07:00", 27}, {"Z07", 26},
	} {
		rows = append(rows, fixture{"\xff" + row.token + "!", chunk{"\xff", row.code, "!"}, nil})
	}
	zeros := strings.Repeat("0", 4096)
	nines := strings.Repeat("9", 4097)
	rows = append(rows,
		fixture{"_2006x", chunk{"_", 275, "x"}, &chunk{"", 264, "006x"}},
		fixture{"Janx", chunk{"Janx", 0, ""}, &chunk{"", 258, "x"}},
		fixture{"Month 15", chunk{"Month ", 1036, ""}, &chunk{"", 262, "th 15"}},
		fixture{"Moné", chunk{"", 262, "é"}, &chunk{"Moné", 0, ""}},
		fixture{"January", chunk{"", 257, ""}, &chunk{"", 258, "uary"}},
		fixture{"Z07:00:00", chunk{"", 28, ""}, &chunk{"", 26, ":00:00"}},
		fixture{".003", chunk{".0", 1038, ""}, &chunk{"", 131106, "3"}},
		fixture{"." + zeros + "x", chunk{"", 34, "x"}, &chunk{"", 268435490, "x"}},
		fixture{"," + nines + "!", chunk{"", 268501027, "!"}, &chunk{"", 65571, "!"}},
	)
	f, err := os.CreateTemp("", "golean-time-layout-review-")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	var input bytes.Buffer
	for _, row := range rows {
		must(enc.Encode(struct {
			Layout []byte
			Want   string
		}{[]byte(row.layout), wire(row.want)}))
		fmt.Fprint(&input, "0")
		for i := range len(row.layout) {
			fmt.Fprint(&input, " ", row.layout[i])
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	rejected := 0
	for i, got := range check.LeanRows("godiff-time-layout-scan", len(rows), &input) {
		row := rows[i]
		if got != wire(row.want) {
			log.Fatalf("row %d got %q, expected %q", i, got, wire(row.want))
		}
		if row.mutant != nil && got != wire(*row.mutant) {
			rejected++
		}
	}
	if rejected != 9 {
		log.Fatalf("rejected %d mutants, expected 9", rejected)
	}
	must(os.Setenv("GOLEAN_TIME_LAYOUT_SCAN", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanLayoutScan", "difftest/time/layout-scan/testdata/export_test.go", "difftest/time/layout-scan/testdata/layout_test.go"))
	fmt.Printf("time layout review: %d pinned Go/Lean cases and %d mutations rejected\n", len(rows), rejected)
}

func wire(c chunk) string {
	raw := func(s string) string {
		out := make([]string, len(s))
		for i := range len(s) {
			out[i] = strconv.Itoa(int(s[i]))
		}
		return strings.Join(out, ",")
	}
	return fmt.Sprintf("%s|%d|%s", raw(c.prefix), c.code, raw(c.suffix))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
