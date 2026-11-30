package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/bits"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	N                 uint16
	Filled            int
	Length, Offset    uint32
	Long              int32
	LI, EI, OI        int
	LC, EC, OC, Prior uint16
	Input             []uint32
	Indices           []uint16
	Want              string
}
type state struct {
	n          uint16
	filled     int
	lit        [256]uint16
	extra, off [32]uint16
	cells      map[uint16]uint32
}

var lengthStarts = []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 10, 12, 14, 16, 20, 24, 28, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 255}

func offsetCode(o uint32) uint32 {
	code := uint32(0)
	if o >= 256 {
		o = o >> 7 & 255
		code = 14
	}
	if o < 4 {
		return code + o
	}
	log := bits.Len32(o) - 1
	return code + uint32(2*log) + (o >> uint(log-1) & 1)
}

func ready(r fixture) state {
	s := state{n: r.N, filled: r.Filled, cells: map[uint16]uint32{}}
	s.lit[r.LI], s.extra[r.EI], s.off[r.OI] = r.LC, r.EC, r.OC
	for _, index := range r.Indices {
		s.cells[index] = 0xabcd0000 + uint32(index)
	}
	return s
}
func (s *state) add(l, o uint32) {
	code := offsetCode(o)
	c := len(lengthStarts)
	for lengthStarts[c-1] > int(uint8(l)) {
		c--
	}
	s.extra[c]++
	s.off[code%32]++
	s.cells[s.n] = 0x40000000 | l<<22 | o | code<<16
	s.n++
}

func (s *state) index(input []uint32) {
	if s.n != 0 {
		s.n, s.filled, s.lit, s.extra, s.off = 0, 0, [256]uint16{}, [32]uint16{}, [32]uint16{}
	}
	for _, word := range input {
		if word < 1<<30 {
			lit := uint8(word)
			s.lit[lit]++
			s.cells[s.n] = uint32(lit)
			s.n++
		} else {
			s.add(word>>22&255, word&65535)
		}
	}
}

func sparse(in []uint16) string {
	var fields []string
	for i, count := range in {
		if count != 0 {
			fields = append(fields, fmt.Sprintf("%d=%d", i, count))
		}
	}
	return strings.Join(fields, ",")
}

func (s state) wire(indices []uint16) string {
	fields := make([]string, len(indices))
	for i, p := range indices {
		fields[i] = strconv.FormatUint(uint64(s.cells[p]), 10)
	}
	return fmt.Sprintf("%d,%d;%s;%s;%s;%s", s.n, s.filled, sparse(s.lit[:]), sparse(s.extra[:]), sparse(s.off[:]), strings.Join(fields, ","))
}

func (s state) tables(prior uint16) string {
	// The writer has one more literal-frequency cell than the copied histograms.
	literals := slices.Concat(s.lit[:], s.extra[:], []uint16{prior})
	offsets := s.off
	n, m, failed := 0, 0, false
	if s.n != 0 {
		for i, v := range literals {
			if v != 0 {
				n = i + 1
			}
		}
		if n == 0 {
			failed = true
		} else {
			for i, v := range offsets {
				if v != 0 {
					m = i + 1
				}
			}
			if m == 0 {
				offsets[0], m = 1, 1
			}
		}
	}
	return fmt.Sprintf("%t,%d,%d;%s;%s", failed, n, m, sparse(literals), sparse(offsets[:]))
}

func expected(r fixture) string {
	base := ready(r)
	single := ready(r)
	single.add(r.Length, r.Offset)
	long := ready(r)
	remaining := r.Long
	for remaining > 258 {
		chunk := int32(258)
		if remaining-chunk < 4 {
			chunk = 255
		}
		long.add(uint32(chunk-3), r.Offset)
		remaining -= chunk
	}
	if remaining > 0 {
		long.add(uint32(remaining-3), r.Offset)
	}
	indexed := ready(r)
	indexed.index(r.Input)
	fresh := state{cells: map[uint16]uint32{}}
	fresh.index(r.Input)
	return strings.Join([]string{single.wire(r.Indices), long.wire(r.Indices), indexed.wire(r.Indices),
		fresh.wire(r.Indices), base.tables(r.Prior), indexed.tables(r.Prior)}, "|")
}

func withIndices(f fixture) fixture {
	f.Indices = []uint16{65535}
	for _, start := range []uint16{0, f.N} {
		for i := range uint16(17) {
			if index := start + i; !slices.Contains(f.Indices, index) {
				f.Indices = append(f.Indices, index)
			}
		}
	}
	return f
}

func main() {
	var rows []fixture
	for length := range 256 {
		for _, off := range []uint32{0, 1, 2, 3, 4, 5, 6, 7, 127, 128, 255, 256, 257, 32767, 32768, 65535, 65536, ^uint32(0)} {
			for _, n := range []uint16{0, 1, 65534, 65535} {
				rows = append(rows, withIndices(fixture{N: n, Filled: -12, Length: uint32(length), Offset: off, Long: int32(245 + length%35),
					LI: 128, EI: 1, OI: int(offsetCode(off)), LC: 65535, EC: 65535, OC: 65535, Prior: uint16(length % 2),
					Input: []uint32{0x100, 0x3fffffff, 0x40000000, 0x80000000 | uint32(length)<<22 | off}}))
			}
		}
	}
	for i := range 32 {
		rows = append(rows, withIndices(fixture{N: 1, Long: -1, EI: i, EC: 1, OI: i, OC: 1}))
	}
	for _, n := range []uint16{0, 1, 65535} {
		for _, length := range []int32{-10, -1, 0, 1, 2, 3, 4, 257, 258, 259, 260, 261, 262, 513, 514, 515, 516, 517, 518, 519, 520, 521} {
			rows = append(rows, withIndices(fixture{N: n, Long: length, Length: 1 << 30, Input: []uint32{0, 255}, EI: 1, EC: 65535}))
		}
	}
	boundaries := len(rows)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			f := fixture{N: uint16(random.Uint32()), Filled: random.Intn(1000) - 500, Length: random.Uint32(), Offset: random.Uint32(),
				Long: int32(random.Intn(3007) - 6), LI: random.Intn(256), EI: random.Intn(32), OI: random.Intn(32),
				LC: uint16(random.Uint32()), EC: uint16(random.Uint32()), OC: uint16(random.Uint32())}
			if i%5 == 0 {
				f.N = 0
				f.Prior = uint16(random.Uint32())
			}
			if i%7 == 0 {
				f.LC, f.EC, f.OC = 0, 0, 0
			}
			for range random.Intn(13) {
				f.Input = append(f.Input, random.Uint32())
			}
			rows = append(rows, withIndices(f))
		}
	}
	var input bytes.Buffer
	for _, r := range rows {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d %d %d %d %d", r.N, r.Filled, r.Length, r.Offset, r.Long, r.LI, r.LC, r.EI, r.EC, r.OI, r.OC, r.Prior, len(r.Input))
		for _, word := range r.Input {
			fmt.Fprint(&input, " ", word)
		}
		for _, index := range r.Indices {
			fmt.Fprint(&input, " ", index)
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-flate-match-tokens")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	enc := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-flate-match-tokens", len(rows), &input) {
		r := rows[i]
		r.Want = expected(r)
		if lean != r.Want {
			log.Fatalf("row %d %+v: Lean %q", i, r, lean)
		}
		must(enc.Encode(r))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_FLATE_MATCH_TOKENS", file.Name()))
	must(check.TestInPackage("compress/flate", "TestGoLeanMatchTokens", "difftest/compress/flate/match-tokens/testdata/match_tokens_test.go"))
	fmt.Printf("%d match-token cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(rows), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
