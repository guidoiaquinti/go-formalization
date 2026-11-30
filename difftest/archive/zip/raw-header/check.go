package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode, NameLength, ExtraLength, Previous, FailAt, Initial, Limit int
	Version, Flags, Method, ModifiedTime, ModifiedDate              uint16
	CRC                                                             uint32
	Compressed, Uncompressed                                        uint64
	Raw, Duplicate, Directory                                       bool
	Want                                                            string
}

func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}

func boundaries() []fixture {
	var rows []fixture
	for _, raw := range []bool{true, false} {
		for _, flags := range []uint16{0, 8, 0xffff} {
			for _, pair := range [][2]int{{0, 0}, {1, 3}, {65535, 1}, {1, 65535}, {65536, 65536}, {0, 65536}} {
				for failAt := range 5 {
					for _, sizes := range [][2]uint64{{1, 2}, {math.MaxUint32, 0}, {0, 1 << 32},
						{1 << 32, 0}, {math.MaxUint64, 1 << 32}} {
						rows = append(rows, fixture{NameLength: pair[0], ExtraLength: pair[1], Version: 13,
							Flags: flags, Method: 0x1234, ModifiedTime: 0x9876, ModifiedDate: 0xabcd,
							CRC: 0x12345678, Compressed: sizes[0], Uncompressed: sizes[1], Raw: raw,
							FailAt: failAt, Limit: 12})
					}
				}
			}
		}
	}
	for mode := 1; mode <= 2; mode++ {
		for previous := range 4 {
			for _, duplicate := range []bool{false, true} {
				for _, n := range []int{1, 65536} {
					for _, dir := range []bool{false, true} {
						for stop := range 5 {
							rows = append(rows, fixture{Mode: mode, NameLength: n, ExtraLength: 2,
								Version: 46, CRC: 93, Compressed: 1 << 32, Uncompressed: 7,
								Previous: previous, Duplicate: duplicate, Directory: dir, FailAt: stop,
								Initial: 103, Limit: 9})
						}
					}
				}
			}
		}
	}
	return rows
}

func sample(rng *rand.Rand) fixture {
	size := func() uint64 {
		if rng.Intn(2) == 0 {
			return uint64(rng.Uint32())
		}
		return rng.Uint64()
	}
	return fixture{Mode: rng.Intn(3), NameLength: 1 + rng.Intn(33), ExtraLength: rng.Intn(33),
		Previous: rng.Intn(4), FailAt: rng.Intn(5), Initial: rng.Intn(10000), Limit: rng.Intn(100),
		Version: uint16(rng.Uint32()), Flags: uint16(rng.Uint32()), Method: uint16(rng.Uint32()),
		ModifiedTime: uint16(rng.Uint32()), ModifiedDate: uint16(rng.Uint32()), CRC: rng.Uint32(),
		Compressed: size(), Uncompressed: size(), Raw: rng.Intn(2) == 0,
		Duplicate: rng.Intn(2) == 0, Directory: rng.Intn(2) == 0}
}

func main() {
	f, err := os.CreateTemp("", "golean-zip-raw-header-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprintln(&input, c.Mode, c.NameLength, c.ExtraLength, c.Version, c.Flags, c.Method,
				c.ModifiedTime, c.ModifiedDate, c.CRC, c.Compressed, c.Uncompressed, bit(c.Raw),
				c.Previous, bit(c.Duplicate), c.FailAt, bit(c.Directory), c.Initial, c.Limit)
		}
		for i, got := range check.LeanRows("godiff-zip-raw-header", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows\n", label, len(rows))
	}
	compare("boundaries", boundaries())
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				rows[i] = sample(rng)
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_ZIP_RAW_HEADER", f.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanRawHeader",
		"difftest/archive/zip/raw-header/testdata/raw_header_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
