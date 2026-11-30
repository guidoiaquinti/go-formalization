package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const epoch = 62135596800

type fixture struct {
	Wall, Ext            uint64
	Mode, Offset         int
	Prefix, Name, Layout []byte
	Want                 string
}

func main() {
	f, err := os.CreateTemp("", "golean-layout-render-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprint(&input, strconv.IntSize, " ", c.Wall, " ", c.Ext, " ", c.Mode, " ", c.Offset, " ", len(c.Prefix), " ", len(c.Name))
			for _, raw := range [][]byte{c.Prefix, c.Name, c.Layout} {
				for _, b := range raw {
					fmt.Fprint(&input, " ", b)
				}
			}
			fmt.Fprintln(&input)
		}
		for i, want := range check.LeanRows("godiff-time-layout-render", len(rows), &input) {
			r := rows[i]
			r.Want = want
			must(enc.Encode(r))
		}
		fmt.Printf("layout render %s: %d rows\n", label, len(rows))
	}
	atoms := []string{"", "Jan", "January", "1", "01", "Monday", "Mon", "2", "_2", "02", "__2", "002", "15", "3", "03", "4", "04", "5", "05",
		"2006", "06", "PM", "pm", "MST", "Z0700", "Z070000", "Z07", "Z07:00", "Z07:00:00", "-0700", "-070000", "-07", "-07:00", "-07:00:00",
		".0", ",000", ".999", ",999999999999", "Januaryx", "_2006", "2006-01-02T15:04:05Z07:00", "2006-01-02T15:04:05.999999999Z07:00", "raw\x00\xff"}
	var fixed []fixture
	for _, atom := range atoms {
		for _, sec := range []int64{-70000000000, -62167219200, -1, 0, 951782400, 253402300799} {
			for _, nano := range []uint64{0, 1, 123456780, 999999999} {
				for i, off := range []int{-3601, -59, 0, 59, 3601} {
					fixed = append(fixed, fixture{Wall: nano, Ext: uint64(sec + epoch), Mode: i % 2, Offset: off, Prefix: []byte{0, 255}, Name: []byte("zone\xff"), Layout: []byte(atom)})
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				mode := rng.Intn(2)
				off := rng.Intn(172803) - 86401
				name := make([]byte, rng.Intn(8))
				rng.Read(name)
				prefix := make([]byte, rng.Intn(8))
				rng.Read(prefix)
				var layout []byte
				for range 1 + rng.Intn(7) {
					layout = append(layout, atoms[rng.Intn(len(atoms))]...)
				}
				if i%9 == 0 {
					layout = []byte(atoms[40+i%2])
				}
				r := fixture{Wall: uint64(rng.Intn(1000000000)), Ext: uint64(rng.Int63n(400000000000) - 160000000000 + epoch),
					Mode: mode, Offset: off, Prefix: prefix, Name: name, Layout: layout}
				if i%5 == 0 {
					r.Wall |= 1<<63 | uint64(rng.Int63n(1<<33))<<30
					r.Ext = rng.Uint64()
				}
				rows[i] = r
			}
			compare(fmt.Sprintf("%d/%d", seed, block), rows)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_LAYOUT_RENDER", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanLayoutRender", "difftest/time/layout-render/testdata/export_test.go", "difftest/time/layout-render/testdata/layout_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
