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
	Base                                 int64
	Pos, Length, First, Last, Peek, Mode int
	Nil                                  bool
	Backing                              []byte
	MaxValue, Scratch                    int
	Presence, Values                     uint64
	ByteLimit                            int64
	Depth                                int
	Want                                 string
}

func wire(data []byte) string {
	fields := make([]string, len(data))
	for i, b := range data {
		fields[i] = strconv.Itoa(int(b))
	}
	return strings.Join(fields, ",")
}

func expected(r fixture) string {
	view := func(start, end int) string {
		capacity := len(r.Backing) - start
		origin := "-"
		if capacity > 0 {
			origin = strconv.Itoa(start)
		}
		return fmt.Sprintf("%t,%s,%d,%s", r.Nil, origin, capacity, wire(r.Backing[start:end]))
	}
	previous, unread := view(r.First, r.Last), view(r.Last, r.Length)
	token := previous
	switch {
	case r.Peek > 0 || r.First < r.Last && r.Backing[r.First] == '#':
		token = "true,-,0,"
	case r.First == r.Last:
		// Even without a recognized suffix, Go returns the consumed prefix.
		// The "null" fixture at first=last=1 distinguishes it from an empty view.
		token = view(0, r.Last)
		for _, suffix := range []string{"]", "[", "}", "{", "true", "false", "null"} {
			if bytes.HasSuffix(r.Backing[:r.Last], []byte(suffix)) {
				token = view(r.Last-len(suffix), r.Last)
				break
			}
		}
	}
	unchanged := slices.Clone(r.Backing)
	first := r.First
	if r.Mode == 2 && r.First < r.Last {
		unchanged[r.First] = '#'
		first = r.Last
	}
	needed := 64
	for needed <= r.MaxValue {
		needed *= 2
	}
	option := fmt.Sprintf(",%d,%d,%d,%d", r.Presence, r.Values, r.ByteLimit, r.Depth)
	state := fmt.Sprintf("%d,%d,%s", first, r.Last, wire(unchanged))
	start, end := r.Base+int64(r.First), r.Base+int64(r.Last)
	offset := r.Base + int64(r.Pos)
	output := r.Base + int64(r.Length)
	return strings.Join([]string{
		state, strconv.FormatBool(r.Pos == r.Length), strconv.FormatInt(offset, 10), strconv.FormatInt(start, 10), strconv.FormatInt(end, 10),
		previous, unread, token, strconv.FormatInt(end, 10), unread, strconv.FormatInt(offset, 10), strconv.FormatInt(output, 10),
		view(0, r.Length), strconv.FormatInt(output, 10), fmt.Sprintf("%d,%t", max(needed, r.Scratch), needed <= r.Scratch),
		"0" + option, "0" + option, "1" + option, "1" + option,
	}, "|")
}

func main() {
	var rows []fixture
	for _, text := range []string{"", "null", "false", "true", "{", "}", "[", "]", "#", "nullx", "xnull", " xfalse", "true#", "hello", "false]", "\x00\xff"} {
		for end := 0; end <= len(text); end++ {
			for first := 0; first <= end; first++ {
				for reader := range 3 {
					for peek := -1; peek <= 1; peek++ {
						for _, base := range []int64{-1 << 63, -1, 0, 1<<63 - 1} {
							data := append([]byte(text), 165, 255, 31)
							rows = append(rows, fixture{Base: base, Pos: end + peek, Length: len(text), First: first, Last: end, Peek: peek, Mode: reader,
								Backing: data, MaxValue: end * 16, Scratch: first * 64, Presence: ^uint64(0), Values: 85, ByteLimit: -1 << 63, Depth: -1})
						}
					}
				}
			}
		}
	}
	for x := 0; x <= 12; x++ {
		edge := 1 << x
		for _, n := range []int{edge - 1, edge, edge + 1} {
			for _, cap := range []int{0, edge - 1, edge, edge + 1, 2 * edge} {
				for _, nilBuffer := range []bool{false, true} {
					rows = append(rows, fixture{MaxValue: n, Scratch: cap, Nil: nilBuffer})
				}
			}
		}
	}
	boundaries := len(rows)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			length := random.Intn(20)
			end := random.Intn(length + 1)
			first := random.Intn(end + 1)
			data := make([]byte, length+random.Intn(10))
			_, err := random.Read(data)
			must(err)
			peak := random.Intn(1025)
			scratch := (1 << bits.Len(uint(peak|63))) + (i%3 - 1)
			rows = append(rows, fixture{Base: int64(random.Uint64()), Pos: length + i%3 - 1, Length: length, First: first, Last: end,
				Peek: i%5 - 1, Mode: i % 3, Backing: data, MaxValue: peak, Scratch: scratch,
				Presence: random.Uint64(), Values: random.Uint64(), ByteLimit: int64(random.Uint64()), Depth: random.Intn(1000) - 50})
		}
	}
	var input bytes.Buffer
	for _, r := range rows {
		nilMark := 0
		if r.Nil {
			nilMark = 1
		}
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d %d %d %d %d %d", uint64(r.Base), r.Pos, r.Length, r.First, r.Last,
			r.Peek, r.Mode, nilMark, r.MaxValue, r.Scratch, r.Presence, r.Values, r.ByteLimit, r.Depth)
		for _, b := range r.Backing {
			fmt.Fprint(&input, " ", b)
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-jsontext-buffer-views")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-jsontext-buffer-views", len(rows), &input) {
		row := rows[i]
		row.Want = expected(row)
		if lean != row.Want {
			log.Fatalf("row %d %+v: Lean %q", i, row, lean)
		}
		must(encoder.Encode(row))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_JSON_BUFFER_VIEWS", file.Name()))
	must(check.TestInPackage("encoding/json/jsontext", "TestGoLeanBufferViews",
		"difftest/encoding/json/jsontext/buffer-views/testdata/buffer_views_test.go"))
	fmt.Printf("%d JSON buffer views agree, including %d boundaries and seeds 17, 2718, 65537\n", len(rows), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
