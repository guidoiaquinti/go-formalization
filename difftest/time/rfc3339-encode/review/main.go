package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Wall, Ext      uint64
	Offset, Length int
	UTC, Nano      bool
	Back           []byte
	Want           string
}

const yearError = "year outside of range [0,9999]"
const zoneError = "timezone hour outside of range [0,23]"

func main() {
	epoch := "1970-01-01T00:00:00Z"
	rows := []fixture{
		row(1970, 0, 0, true, false, 0, 0, epoch, epoch, "", "", false, false, ""),
		row(1970, 0, 120000000, true, false, 32, 1, epoch, "1970-01-01T00:00:00.12Z", "!"+epoch+strings.Repeat("?", 11), "!1970-01-01T00:00:00.12Z000000??", true, true, ""),
		row(1970, -1, 0, false, true, 0, 0, "1970-01-01T00:00:00+00:00", "1970-01-01T00:00:00+00:00", "", "", false, false, ""),
		row(1970, 86400, 0, false, false, 6, 1, "1970-01-01T00:00:00+24:00", "1970-01-01T00:00:00+24:00", "!1970-", "!1970-", false, false, zoneError),
		row(10000, 90000, 0, false, false, 5, 1, "10000-01-01T00:00:00+25:00", "10000-01-01T00:00:00+25:00", "!????", "!????", false, false, yearError),
		row(0, 86399, 0, false, false, 0, 0, "0000-01-01T00:00:00+23:59", "0000-01-01T00:00:00+23:59", "", "", false, false, ""),
	}
	f, err := os.CreateTemp("", "golean-rfc3339-review-")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range rows {
		must(enc.Encode(c))
		fmt.Fprint(&input, strconv.IntSize, " ", c.Wall, " ", c.Ext, " ", c.Offset, " ", flag(c.UTC), " ", flag(c.Nano), " ", c.Length)
		for _, b := range c.Back {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	results := check.LeanRows("godiff-time-rfc3339-encode", len(rows), &input)
	for i, got := range results {
		if got != rows[i].Want {
			log.Fatalf("row %d: got %q expected %q", i, got, rows[i].Want)
		}
	}
	mutations := []struct {
		row, field int
		wrong      string
	}{
		{1, 0, observation("!1970-01-01T00:00:00.12Z", "!1970-01-01T00:00:00.12Z000000??", true)},
		{4, 1, observation("!10000-01-01T00:00:00+25:00", "!????", false) + ":" + zoneError},
		{3, 2, "error:custom: " + zoneError + ":" + wire("!?????") + ":false"},
		{3, 3, "error:" + zoneError + ":" + wire("!1970-") + ":false"},
		{4, 4, "error:" + yearError},
		{0, 5, wire(epoch)},
	}
	for i, m := range mutations {
		if strings.Split(results[m.row], "|")[m.field] == m.wrong {
			log.Fatalf("accepted mutant %d", i)
		}
	}
	must(os.Setenv("GOLEAN_TIME_RFC3339_ENCODE", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanRFC3339Encode", "difftest/time/rfc3339-encode/testdata/export_test.go", "difftest/time/rfc3339-encode/testdata/encode_test.go"))
	fmt.Printf("RFC 3339 encoder review: %d pinned Go/Lean observations and %d mutants rejected\n", len(rows), len(mutations))
}

func row(year, offset, nanos int, utc, nano bool, capacity, length int, reg, strict, oldReg, oldStrict string, sharedReg, sharedStrict bool, failure string) fixture {
	backing := strings.Repeat("?", capacity)
	if length == 1 {
		backing = "!" + backing[1:]
	}
	prefix := backing[:length]
	ext := uint64(time.Date(year, 1, 1, 0, 0, 0, 0, time.FixedZone("fixed", offset)).Unix()) + 62135596800
	regular := observation(prefix+reg, oldReg, sharedReg)
	strictObs := observation(prefix+strict, oldStrict, sharedStrict)
	custom, text, marshalText, jsonText := strictObs, strictObs, wire(strict), wire("\""+strict+"\"")
	if failure != "" {
		custom = "error:custom: " + failure + ":" + wire(oldStrict) + ":false"
		text = "error:Time.AppendText: " + failure + ":" + wire(oldStrict) + ":false"
		marshalText = "error:Time.MarshalText: " + failure
		jsonText = "error:Time.MarshalJSON: " + failure
	}
	return fixture{uint64(nanos), ext, offset, length, utc, nano, []byte(backing),
		strings.Join([]string{regular, strictObs + ":" + failure, custom, text, marshalText, jsonText}, "|")}
}

func observation(visible, old string, shared bool) string {
	return fmt.Sprintf("%s:%s:%t", wire(visible), wire(old), shared)
}

func wire(s string) string {
	cells := make([]string, len(s))
	for i := range len(s) {
		cells[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(cells, ",")
}

func flag(b bool) int {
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
