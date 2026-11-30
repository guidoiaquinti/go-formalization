package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type callback struct{ Code, Value int }

type fixture struct {
	Window, Output, Input                                                    []byte
	Actions                                                                  []callback
	Read, Written, Full, Final, Error, Copy, Chunk, Terminal, Last, Capacity int
	Want                                                                     string
}

func stored(data []byte, length int, valid bool) []byte {
	complement := ^uint16(length)
	if !valid {
		complement ^= 1
	}
	return append([]byte{byte(length), byte(length >> 8), byte(complement), byte(complement >> 8)}, data...)
}

func main() {
	var cases []fixture
	for _, size := range []int{1, 4, 9, 17} {
		for _, written := range []int{0, size / 2, size} {
			for _, rd := range []int{0, written} {
				for final := range 2 {
					for _, input := range [][]byte{nil, {3}, {3, 0, 252}, stored(nil, 0, true),
						stored([]byte{8, 6, 7}, 3, true), stored([]byte{8}, 9, true), stored(nil, 1, false), stored(make([]byte, 32), 32, true)} {
						for end := range 4 {
							window := make([]byte, size)
							for i := range window {
								window[i] = byte(201 + i)
							}
							cases = append(cases, fixture{Window: window, Output: []byte{3, 2}, Input: input,
								Actions: []callback{{0, 71}, {2, end}}, Read: rd, Written: written, Full: written % 2, Final: final,
								Error: end, Copy: len(input), Chunk: 1 + end, Terminal: 1 + 2*(end%2), Last: end % 2, Capacity: end})
						}
					}
				}
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		randomBytes := func(size int) []byte {
			data := make([]byte, size)
			_, err := random.Read(data)
			must(err)
			return data
		}
		for i := range 20_000 {
			size := 1 + random.Intn(32)
			written := random.Intn(size + 1)
			input := randomBytes(random.Intn(33))
			if i%3 != 0 {
				input = stored(input, random.Intn(40), i%7 != 0)
			}
			var actions []callback
			for range random.Intn(5) {
				actions = append(actions, callback{random.Intn(2), random.Intn(256)})
			}
			actions = append(actions, callback{2 + random.Intn(2), random.Intn(256)})
			c := fixture{Window: randomBytes(size), Output: randomBytes(random.Intn(6)), Input: input, Actions: actions,
				Read: random.Intn(written + 1), Written: written, Full: random.Intn(2), Final: random.Intn(2),
				Copy: random.Intn(40), Chunk: 1 + random.Intn(7), Terminal: 1 + 2*random.Intn(2), Last: random.Intn(2), Capacity: random.Intn(13)}
			if i%3 == 0 {
				c.Output = nil
			}
			if i%5 == 0 {
				c.Error = random.Intn(4)
			}
			cases = append(cases, c)
		}
	}
	file, err := os.CreateTemp("", "golean-flate-stored-block-read")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for start := 0; start < len(cases); start += 1500 {
		block := cases[start:min(start+1500, len(cases))]
		var input bytes.Buffer
		for _, c := range block {
			fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d %d %d %d %d", len(c.Window), c.Read, c.Written, c.Full, c.Final, c.Error,
				c.Copy, c.Chunk, c.Terminal, c.Last, c.Capacity, len(c.Output), len(c.Input))
			for _, list := range [][]byte{c.Window, c.Output, c.Input} {
				for _, n := range list {
					fmt.Fprintf(&input, " %d", n)
				}
			}
			for _, action := range c.Actions {
				fmt.Fprintf(&input, " %d %d", action.Code, action.Value)
			}
			input.WriteByte('\n')
		}
		for i, lean := range check.LeanRows("godiff-flate-stored-block-read", len(block), &input) {
			c := block[i]
			c.Want = lean
			must(encoder.Encode(c))
		}
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_FLATE_STORED_BLOCK_READ", file.Name()))
	must(check.TestInPackage("compress/flate", "TestGoLeanStoredBlockRead",
		"difftest/compress/flate/stored-block-read/testdata/stored_block_read_test.go"))
	fmt.Printf("%d stored block reader cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
