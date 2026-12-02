package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Format, Layout string
	Prior, Base    uint64
	OK             bool
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	custom := uint64(^uint(0))
	add := func(raw string, prior uint64, ok bool, base uint64, layout string) {
		rows = append(rows, fixture{raw, layout, prior, base, ok})
		fmt.Fprint(&wire, custom, " ", prior)
		for _, r := range raw {
			fmt.Fprintf(&wire, " %d", r)
		}
		fmt.Fprintln(&wire)
	}
	for _, prior := range []uint64{0, 1000} {
		for _, named := range []struct{ name, layout string }{
			{"ANSIC", time.ANSIC}, {"UnixDate", time.UnixDate}, {"RubyDate", time.RubyDate},
			{"RFC822", time.RFC822}, {"RFC822Z", time.RFC822Z}, {"RFC850", time.RFC850},
			{"RFC1123", time.RFC1123}, {"RFC1123Z", time.RFC1123Z}, {"Kitchen", time.Kitchen},
			{"Stamp", time.Stamp}, {"StampMilli", time.StampMilli}, {"StampMicro", time.StampMicro},
			{"StampNano", time.StampNano}, {"DateTime", time.DateTime}, {"DateOnly", time.DateOnly},
			{"TimeOnly", time.TimeOnly},
		} {
			add(named.name, prior, true, custom, named.layout)
		}
		add("RFC3339", prior, true, 0, time.RFC3339)
		add("RFC3339Nano", prior, true, 0, time.RFC3339Nano)
		for i, name := range []string{"unix", "unixmilli", "unixmicro", "unixnano"} {
			add(name, prior, true, []uint64{1, 1000, 1000000, 1000000000}[i], "prior")
		}
		add("", prior, false, prior, "prior")
		for _, raw := range []string{"Layout", "X_²", "X界", "UnIx"} {
			add(raw, prior, false, custom, "prior")
		}
		for _, raw := range []string{"2006", "_X", "界X", "X-2006", "X🙂", "X "} {
			add(raw, prior, true, custom, raw)
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		letters := []rune("azAZ_09界²Ⅷ")
		for i := range 20000 {
			var raw strings.Builder
			raw.WriteByte('X')
			for range rng.Intn(15) {
				raw.WriteRune(letters[rng.Intn(len(letters))])
			}
			ok := i%2 == 0
			layout := "prior"
			if ok {
				raw.WriteRune([]rune{'-', ' ', '🙂'}[rng.Intn(3)])
				layout = raw.String()
			}
			add(raw.String(), rng.Uint64(), ok, custom, layout)
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-time-init-format", len(rows), &wire) {
		row := rows[i]
		var octets []string
		for _, b := range []byte(row.Layout) {
			octets = append(octets, strconv.Itoa(int(b)))
		}
		if want := fmt.Sprintf("%t %d|%s", row.OK, row.Base, strings.Join(octets, ",")); got != want {
			return fmt.Errorf("row %d %+v: Lean %q, want %q", i, row, got, want)
		}
	}
	f, err := os.CreateTemp("", "golean-time-init-format-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = gob.NewEncoder(f).Encode(rows)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_TIME_INIT_FORMAT", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanTimeInitFormat", "difftest/encoding/json/v2/time-init-format/testdata/format_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
