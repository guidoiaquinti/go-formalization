package main

import (
	"bytes"
	"compress/flate"
	"encoding/gob"
	"fmt"
	"io"
	"log"
	"math/bits"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
	"github.com/guidoiaquinti/go-formalization/difftest/internal/deflatefixture"
)

type fixture struct {
	Bits                                                                                                 uint32
	Width, Offset, Failure, Sticky, Seed, Mode, Final, StepState, CopyLen, CopyDist, Chunk, Rd, Wr, Full int
	Window, Output, Block, Direct                                                                        []byte
	Want                                                                                                 string
}

func fixed(p *deflatefixture.BitStream, symbol int) {
	var code, width int
	switch {
	case symbol < 144:
		code, width = symbol+0x30, 8
	case symbol < 256:
		code, width = symbol-144+0x190, 9
	case symbol < 280:
		code, width = symbol-256, 7
	default:
		code, width = symbol-280+0xc0, 8
	}
	p.Put(int(bits.Reverse16(uint16(code)))>>(16-width), width)
}

func fixedDistance(p *deflatefixture.BitStream, distance, extra int) {
	p.Put(int(bits.Reverse8(uint8(distance)))>>3, 5)
	if distance >= 4 && distance < 30 {
		p.Put(extra, (distance-2)/2)
	}
}

func writerPacket(kind, n int) ([]byte, []byte) {
	const char = 'A'
	witness := bytes.Repeat([]byte{char}, n)
	p := new(deflatefixture.BitStream)
	p.Put(2*kind+1, 3)
	switch kind {
	case 0:
		p.Put(0, 5)
		p.Put(n, 16)
		p.Put(65535-n, 16)
		for range n {
			p.Put(char, 8)
		}
	case 1:
		for range n {
			fixed(p, char)
		}
		fixed(p, 256)
	default:
		lens := make([]int, 258)
		lens[char], lens[256], lens[257] = 1, 1, 1
		deflatefixture.AppendHeader(p, lens, 257, 1, 2)
		for range n {
			p.Put(0, 1)
		}
		p.Put(1, 1)
	}
	return p.Data, witness
}

func regularPackets() [][]byte {
	var packets [][]byte
	for kind := range 3 {
		for _, size := range []int{0, 1, 7, 17, 33, 63} {
			wire, want := writerPacket(kind, size)
			r := flate.NewReader(bytes.NewReader(wire))
			actual, err := io.ReadAll(r)
			must(err)
			must(r.Close())
			if !bytes.Equal(actual, want) {
				log.Fatalf("invalid independently built packet %x", wire)
			}
			packets = append(packets, wire)
		}
	}
	packets = append(packets, nil, []byte{7}, []byte{1, 3, 0}, []byte{5, 255, 255})
	return packets
}

func directPacket(symbol, distance, width int) []byte {
	p := new(deflatefixture.BitStream)
	fixed(p, symbol)
	if symbol >= 265 && symbol < 285 {
		p.Put(1, (symbol-257)/4-1)
	}
	if symbol >= 257 && symbol < 286 {
		fixedDistance(p, distance, width)
	}
	fixed(p, 256)
	return p.Data
}

func main() {
	packets := regularPackets()
	var cases []fixture
	for _, size := range []int{1, 4, 19, 33} {
		for _, count := range []int{0, size / 2, size - 1} {
			for step := range 3 {
				for _, block := range packets {
					for _, symbol := range []int{65, 256, 257, 264, 265, 269, 277, 284, 285, 286, 287} {
						c := fixture{Offset: 11, Failure: 1, Sticky: 4, Mode: 1, Final: len(cases) % 2, StepState: step, Chunk: 1 + len(cases)%4,
							Rd: count / 2, Wr: count, Full: 1, CopyLen: 17, CopyDist: 1, Window: bytes.Repeat([]byte{57}, size),
							Output: []byte{9, 8}, Block: block, Direct: directPacket(symbol, len(cases)%32, 7), Seed: len(cases) % 2}
						if symbol == 65 && step != 1 && len(cases)%2 == 0 {
							c.Mode = 2
							c.Direct = []byte{4} // 'A' then the code for EOB.
						}
						cases = append(cases, c)
					}
				}
			}
		}
	}
	fixedCount := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		randomBytes := func(n int) []byte {
			data := make([]byte, n)
			_, err := random.Read(data)
			must(err)
			return data
		}
		for i := range 20_000 {
			size := 1 + random.Intn(33)
			wr := random.Intn(size)
			copyState := random.Intn(3)
			c := fixture{Offset: random.Intn(80), Failure: 1 + random.Intn(2), Sticky: 4 * (i % 2), Seed: random.Intn(2),
				Mode: 1 + random.Intn(2), Final: random.Intn(2), StepState: copyState, CopyLen: random.Intn(275),
				CopyDist: 1 + random.Intn(size), Chunk: 1 + random.Intn(6), Rd: random.Intn(wr + 1), Wr: wr, Full: 1,
				Window: randomBytes(size), Output: randomBytes(random.Intn(5)),
				Block: randomBytes(random.Intn(25)), Direct: randomBytes(random.Intn(19))}
			if i%4 == 0 {
				c.Block = packets[random.Intn(len(packets))]
				c.Mode = 1
				c.Direct = directPacket(257+random.Intn(31), random.Intn(32), random.Intn(512))
			} else {
				c.Width = random.Intn(17)
				c.Bits = random.Uint32() & uint32(1<<c.Width-1)
			}
			cases = append(cases, c)
		}
	}
	file, err := os.CreateTemp("", "golean-compressed-block-read")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for start := 0; start < len(cases); start += 1200 {
		block := cases[start:min(start+1200, len(cases))]
		var input bytes.Buffer
		for _, c := range block {
			fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d",
				c.Bits, c.Width, c.Offset, c.Failure, c.Sticky, c.Seed, c.Mode, c.Final, c.StepState, c.CopyLen, c.CopyDist,
				c.Chunk, len(c.Window), c.Rd, c.Wr, c.Full, len(c.Output), len(c.Block))
			for _, data := range [][]byte{c.Window, c.Output, c.Block, c.Direct} {
				for _, v := range data {
					fmt.Fprintf(&input, " %d", v)
				}
			}
			input.WriteByte('\n')
		}
		for i, lean := range check.LeanRows("godiff-flate-compressed-block-read", len(block), &input) {
			c := block[i]
			c.Want = lean
			must(encoder.Encode(c))
		}
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_FLATE_COMPRESSED_BLOCK_READ", file.Name()))
	must(check.TestInPackage("compress/flate", "TestGoLeanCompressedBlockRead",
		"difftest/compress/flate/compressed-block-read/testdata/compressed_block_test.go",
		"difftest/compress/flate/huffman-decoding/testdata/huffman_decoding_test.go",
		"difftest/compress/flate/stored-block-read/testdata/stored_block_read_test.go"))
	fmt.Printf("%d compressed block reader cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixedCount)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
