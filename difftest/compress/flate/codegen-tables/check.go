package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type observe struct {
	Group, Index int
	Count        uint16
	Word         uint32
}

type fixture struct {
	Lit, Off []byte
	Symbols  []observe
	Want     string
}

func wire[T ~byte | ~uint16](data []T) string {
	parts := make([]string, len(data))
	for i, b := range data {
		parts[i] = strconv.Itoa(int(b))
	}
	return strings.Join(parts, ",")
}

func generate(lengths []byte) ([]byte, [19]uint16) {
	var encoded []byte
	var frequency [19]uint16
	emit := func(code byte, extra int) {
		frequency[code]++
		encoded = append(encoded, code)
		if code >= 16 {
			encoded = append(encoded, byte(extra))
		}
	}
	for i := 0; i < len(lengths); {
		j := i + 1
		for j < len(lengths) && lengths[j] == lengths[i] {
			j++
		}
		value, count := lengths[i], j-i
		if value == 0 {
			for count >= 11 {
				chunk := min(count, 138)
				emit(18, chunk-11)
				count -= chunk
			}
			if count >= 3 {
				emit(17, count-3)
				count = 0
			}
		} else {
			emit(value, 0)
			count--
			for count >= 3 {
				chunk := min(count, 6)
				emit(16, chunk-3)
				count -= chunk
			}
		}
		for range count {
			emit(value, 0)
		}
		i = j
	}

	// Decode the encoding independently to check that no lengths were changed.
	var decoded []byte
	for i := 0; i < len(encoded); i++ {
		b := encoded[i]
		switch b {
		case 16:
			i++
			decoded = append(decoded, bytes.Repeat([]byte{decoded[len(decoded)-1]}, int(encoded[i])+3)...)
		case 17:
			i++
			decoded = append(decoded, make([]byte, int(encoded[i])+3)...)
		case 18:
			i++
			decoded = append(decoded, make([]byte, int(encoded[i])+11)...)
		default:
			decoded = append(decoded, b)
		}
	}
	if !bytes.Equal(decoded, lengths) {
		log.Fatalf("wrong encoding %v for %v", encoded, lengths)
	}
	original := append(bytes.Clone(lengths), 255)
	copy(original, append(encoded, 255))
	return original, frequency
}

func expected(row fixture) string {
	missing := false
	for _, s := range row.Symbols {
		limit := 30
		if s.Group == 0 {
			limit = 256
		}
		if s.Index < limit && s.Count > 0 && s.Word == 0 {
			missing = true
		}
	}
	data, counts := generate(slices.Concat(row.Lit, row.Off))
	return fmt.Sprintf("%t|%s|%s|true", !missing, wire(data), wire(counts[:]))
}

func splitFixture(lengths []byte, lit int, symbols []observe) fixture {
	return fixture{Lit: lengths[:lit], Off: lengths[lit:], Symbols: symbols}
}

func main() {
	var rows []fixture
	for size := range 16 {
		for n := range 317 {
			lengths := bytes.Repeat([]byte{byte(size)}, n)
			rows = append(rows, splitFixture(lengths, min(n, 286), nil))
		}
	}
	for group, limit := range []int{256, 32, 32} {
		for i := range limit {
			for _, count := range []uint16{0, 1, 65535} {
				for _, word := range []uint32{0, 1, 256, ^uint32(0)} {
					rows = append(rows, splitFixture([]byte{0, 13, 15, 0, 0, 0, 0, 11, 11}, 6, []observe{{group, i, count, word}}))
				}
			}
		}
	}
	for _, n := range []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 137, 138, 139, 140, 148, 149, 275, 276, 277} {
		for _, offset := range []int{0, 1, 2, 3, 5, 10, 11, 29, 30} {
			raw := append(bytes.Repeat([]byte{12}, 286-n), bytes.Repeat([]byte{0}, n+offset)...)
			rows = append(rows, splitFixture(raw, 286, nil))
		}
	}
	boundaries := len(rows)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 20_000 {
			lit, off := random.Intn(287), random.Intn(31)
			lengths := make([]byte, lit+off)
			for i := 0; i < len(lengths); {
				size := byte(random.Intn(16))
				n := 1 + random.Intn(16)
				if size == 0 {
					n = 3 + random.Intn(160)
				}
				end := min(i+n, len(lengths))
				for j := i; j < end; j++ {
					lengths[j] = size
				}
				i = end
			}
			var symbols []observe
			seen := make(map[[2]int]bool)
			for range 1 + random.Intn(12) {
				g := random.Intn(3)
				limit := 32
				if g == 0 {
					limit = 256
				}
				i := random.Intn(limit)
				key := [2]int{g, i}
				if seen[key] {
					continue
				}
				seen[key] = true
				s := observe{g, i, uint16(random.Intn(65536)), random.Uint32()}
				if random.Intn(12) == 0 {
					s.Word = 0
				}
				if random.Intn(6) == 0 {
					s.Count = 0
				}
				symbols = append(symbols, s)
			}
			rows = append(rows, splitFixture(lengths, lit, symbols))
		}
	}
	var input bytes.Buffer
	for _, r := range rows {
		fmt.Fprint(&input, len(r.Lit), " ", len(r.Off))
		for _, b := range slices.Concat(r.Lit, r.Off) {
			fmt.Fprint(&input, " ", b)
		}
		for _, s := range r.Symbols {
			fmt.Fprintf(&input, " %d %d %d %d", s.Group, s.Index, s.Count, s.Word)
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-flate-codegen-tables")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	enc := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-flate-codegen-tables", len(rows), &input) {
		row := rows[i]
		row.Want = expected(row)
		if lean != row.Want {
			log.Fatalf("row %d %+v: Lean %q", i, row, lean)
		}
		must(enc.Encode(row))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_FLATE_CODEGEN_TABLES", file.Name()))
	must(check.TestInPackage("compress/flate", "TestGoLeanCodegenTables", "difftest/compress/flate/codegen-tables/testdata/codegen_tables_test.go"))
	fmt.Printf("%d code length cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(rows), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
