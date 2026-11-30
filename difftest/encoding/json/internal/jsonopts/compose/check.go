package main

import (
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
	Present, Enable, Throws               bool
	InitPresence, InitValues              uint64
	SourcePresence, SourceValues, Encoded uint64
	Word                                  int64
	Depth                                 int
	Ops                                   [3]int
	Options, Request                      int
	Text, Want                            string
}

type state struct {
	presence, values          uint64
	indent, prefix            string
	byteLimit                 int64
	depth, marshal, unmarshal int
	format                    string
}

func (v state) String() string {
	return fmt.Sprintf("%d %d x%x x%x %d %d %d %d x%x", v.presence, v.values, v.indent, v.prefix,
		v.byteLimit, v.depth, v.marshal, v.unmarshal, v.format)
}

func (v *state) set(index int, enabled bool) {
	bit := uint64(1) << index
	v.presence |= bit
	if enabled {
		v.values |= bit
	} else {
		v.values &^= bit
	}
}

func (v state) has(index int) bool { return v.presence&(uint64(1)<<index) != 0 }
func (v state) get(index int) bool { return v.values&(uint64(1)<<index) != 0 }

func initial(c fixture) state {
	return state{c.InitPresence, c.InitValues, "a", "b", 17, 19, 1, 2, "first"}
}

func source(c fixture) state {
	return state{c.SourcePresence, c.SourceValues, "c", "d", -13, -17, 3, 4, "second"}
}

func merge(v *state, replacement state) {
	for i := range 64 {
		if replacement.has(i) {
			v.set(i, replacement.get(i))
		} else if replacement.get(i) {
			v.values |= uint64(1) << i
		}
	}
	if replacement.has(14) {
		v.indent = replacement.indent
	}
	if replacement.has(15) {
		v.prefix = replacement.prefix
	}
	if replacement.has(16) {
		v.byteLimit = replacement.byteLimit
	}
	if replacement.has(17) {
		v.depth = replacement.depth
	}
	if replacement.has(25) {
		v.marshal = replacement.marshal
	}
	if replacement.has(26) {
		v.unmarshal = replacement.unmarshal
	}
	if replacement.has(28) {
		v.format = replacement.format
	}
}

func apply(c fixture, code int, to *state) string {
	if code == 0 {
		return "ok"
	}
	if to == nil || code == 8 {
		return "nil"
	}
	switch code {
	case 1:
		for i := 1; i < 64; i++ {
			if c.Encoded&(uint64(1)<<i) != 0 {
				to.set(i, c.Encoded%2 == 1)
			}
		}
	case 2:
		to.set(29, c.Enable)
	case 3:
		to.set(11, true)
		to.set(14, true)
		to.indent = c.Text
	case 4:
		to.set(11, true)
		to.set(15, true)
		to.prefix = c.Text
	case 5:
		to.set(16, true)
		to.byteLimit = c.Word
	case 6:
		to.set(17, true)
		to.depth = c.Depth
	case 7:
		merge(to, source(c))
	case 9:
		return "unknown"
	case 10:
		merge(to, initial(c))
	}
	return "ok"
}

func query(c fixture) string {
	var options state
	switch c.Options {
	case 7:
		options = source(c)
	case 8:
		if c.Throws {
			return "true setter"
		}
		return "true nil"
	case 10:
		options = initial(c)
	default:
		if status := apply(c, c.Options, &options); status != "ok" {
			return "false " + status
		}
	}
	if c.Throws {
		return "true setter"
	}
	switch c.Request {
	case 0:
		if !options.has(18) && options.get(27) {
			return "true true true"
		}
		return fmt.Sprintf("true %t %t", options.get(18), options.has(18))
	case 1:
		return fmt.Sprintf("true %t %t", options.get(11), options.has(11))
	case 2:
		return fmt.Sprintf("true %t %t", options.get(29), options.has(29))
	case 3:
		if options.has(14) {
			return fmt.Sprintf("true x%x true", options.indent)
		}
		return "true x false"
	case 4:
		if options.has(15) {
			return fmt.Sprintf("true x%x true", options.prefix)
		}
		return "true x false"
	case 5:
		if options.has(16) {
			return fmt.Sprintf("true %d true", options.byteLimit)
		}
		return "true 0 false"
	case 6:
		if options.has(17) {
			return fmt.Sprintf("true %d true", options.depth)
		}
		return "true 0 false"
	default:
		return "true unknown"
	}
}

func expected(c fixture) string {
	var to *state
	if c.Present {
		value := initial(c)
		to = &value
	}
	status := "ok"
	for _, op := range c.Ops {
		status = apply(c, op, to)
		if status != "ok" {
			break
		}
	}
	display := "nil"
	if to != nil {
		display = to.String()
	}
	return status + " " + display + "|" + query(c)
}

func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}

func main() {
	var cases []fixture
	for first := range 11 {
		for second := range 11 {
			for request := range 8 {
				for _, mode := range []int{0, 1, 2, 3, 4} {
					cases = append(cases, fixture{Present: mode != 4, Enable: mode%2 == 0, Throws: mode == 3,
						InitPresence: 1 << 27, InitValues: 1 << 27, SourcePresence: 1 << 18, SourceValues: 1 << 14,
						Encoded: 1<<27 | 1, Word: math.MaxInt64, Depth: -1, Ops: [3]int{first, second, 6},
						Options: (first + mode) % 11, Request: request, Text: "\xff\t"})
				}
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			data := make([]byte, random.Intn(13))
			random.Read(data)
			c := fixture{Present: i%8 != 0, Enable: i%2 == 0, Throws: i%13 == 0,
				InitPresence: random.Uint64(), InitValues: random.Uint64(), SourcePresence: random.Uint64(),
				SourceValues: random.Uint64(), Encoded: random.Uint64(), Word: int64(random.Uint64()), Depth: int(random.Uint64()),
				Options: random.Intn(11), Request: random.Intn(8), Text: string(data)}
			for j := range c.Ops {
				c.Ops[j] = random.Intn(11)
			}
			cases = append(cases, c)
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, bit(c.Present), " ", c.InitPresence, " ", c.InitValues, " ", c.SourcePresence,
			" ", c.SourceValues, " ", c.Encoded, " ", c.Word, " ", c.Depth, " ", bit(c.Enable),
			" ", c.Ops[0], " ", c.Ops[1], " ", c.Ops[2], " ", c.Options, " ", c.Request, " ", bit(c.Throws))
		for i := range len(c.Text) {
			fmt.Fprint(&input, " ", c.Text[i])
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-jsonopts-compose")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-jsonopts-compose", len(cases), &input) {
		c := cases[i]
		c.Want = expected(c)
		if lean != c.Want {
			log.Fatalf("case %+v: Lean got %q", c, lean)
		}
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_JSONOPTS_COMPOSE", file.Name()))
	must(check.TestInPackage("encoding/json/internal/jsonopts", "TestGoLeanComposeOptions",
		"difftest/encoding/json/internal/jsonopts/compose/testdata/compose_test.go"))
	fmt.Printf("%d option cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
