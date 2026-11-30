package main

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Bits             uint64
	NBits            uint8
	NBytes, Previous int
	EOB              uint32
	Status, Sink     int
	Value            uint32
	Width            uint8
	Code             uint32
	Length           uint16
	EOF              bool
	Payload          []byte
	Want             string
}

type writer struct {
	bits                           uint64
	nbits                          uint8
	queued, previous, status, sink int
	eob                            uint32
	buffer                         [264]byte
	writes                         [][]byte
}

func sparse(data []byte) string {
	var wire strings.Builder
	fmt.Fprintf(&wire, "%d:", len(data))
	first := true
	for i, v := range data {
		if v == 0 {
			continue
		}
		if !first {
			wire.WriteByte(',')
		}
		first = false
		fmt.Fprintf(&wire, "%d=%d", i, v)
	}
	return wire.String()
}

func (w writer) receipt() string {
	traces := make([]string, len(w.writes))
	for i, call := range w.writes {
		traces[i] = sparse(call)
	}
	return fmt.Sprintf("%d,%d,%d,%d,%d;%s;%s", w.bits, w.nbits, w.queued, w.previous, w.status,
		sparse(w.buffer[:]), strings.Join(traces, "/"))
}

func (w *writer) send(data []byte) {
	if w.status != 0 {
		return
	}
	w.writes = append(w.writes, bytes.Clone(data))
	if (w.sink == 1 && len(w.writes) == 1) || (w.sink == 3 && len(w.writes) == 2) {
		w.status = 2
	}
}

func (w *writer) chunk() {
	binary.LittleEndian.PutUint64(w.buffer[w.queued:], w.bits)
	w.bits >>= 48
	w.nbits -= 48
	n := w.queued + 6
	switch {
	case n < 246:
		w.queued = n
	case w.status == 0:
		w.send(w.buffer[:n])
		w.queued = 0
	}
}

func (w *writer) add(value uint64, length uint8) {
	w.bits |= value << (w.nbits % 64)
	w.nbits += length
	if w.nbits >= 48 {
		w.chunk()
	}
}

func (w *writer) terminatePrevious() {
	if w.previous == 0 {
		return
	}
	w.add(uint64(w.eob/256), uint8(w.eob))
	w.previous = 0
}

func (w *writer) drain() int {
	width := (int(w.nbits) + 7) / 8
	var littleEndian [8]byte
	binary.LittleEndian.PutUint64(littleEndian[:], w.bits)
	copy(w.buffer[w.queued:], littleEndian[:width])
	w.nbits = 0
	w.bits >>= width * 8
	return w.queued + width
}

func (w *writer) flush() {
	if w.status != 0 {
		w.nbits = 0
		return
	}
	w.terminatePrevious()
	n := w.drain()
	w.bits = 0
	if n != 0 {
		w.send(w.buffer[:n])
	}
	w.queued = 0
}

func (w *writer) bytes(payload []byte) {
	if w.status != 0 {
		return
	}
	if w.nbits%8 != 0 {
		w.status = 3
		return
	}
	n := w.drain()
	if n != 0 {
		w.send(w.buffer[:n])
	}
	w.queued = 0
	w.send(payload)
}

func expected(r fixture) string {
	original := writer{bits: r.Bits, nbits: r.NBits, queued: r.NBytes, previous: r.Previous, status: r.Status, sink: r.Sink, eob: r.EOB}
	original.buffer[0], original.buffer[245], original.buffer[263] = 165, 90, 255
	flag := uint64(0)
	if r.EOF {
		flag = 1
	}
	var results []string
	for _, apply := range []func(*writer){
		func(w *writer) { w.send(r.Payload) },
		func(w *writer) { w.add(uint64(int64(int32(r.Value))), r.Width) },
		func(w *writer) { w.add(uint64(r.Code/256), uint8(r.Code)) },
		func(w *writer) { w.nbits += 48; w.chunk() },
		func(w *writer) { w.bytes(r.Payload) },
		func(w *writer) { w.flush() },
		func(w *writer) {
			if w.status != 0 {
				return
			}
			w.terminatePrevious()
			w.add(2+flag, 3)
		},
		func(w *writer) {
			if w.status != 0 {
				return
			}
			w.terminatePrevious()
			if r.Length == 0 && r.EOF {
				// Ending the previous block can fail while sending its queued bytes.
				// The zero-length final block then skips the fixed header but still pushes its EOB.
				if w.status == 0 {
					w.add(3, 3)
				}
				w.add(0, 7)
				w.flush()
				return
			}
			w.add(flag, 3)
			w.flush()
			w.add(uint64(r.Length)|uint64(^r.Length)<<16, 32)
		},
	} {
		w := original
		apply(&w)
		results = append(results, w.receipt())
	}
	return strings.Join(results, "|")
}

func main() {
	var rows []fixture
	for bits := range 48 {
		for _, bytes := range []int{0, 1, 6, 238, 239, 240, 241, 245} {
			for sink := range 4 {
				for flags := range 8 {
					rows = append(rows, fixture{Bits: 0xff_eedd_ccbb_aa99, NBits: uint8(bits),
						NBytes: bytes, Previous: flags & 1, Status: (flags >> 1) & 1, Sink: sink,
						EOB: 0x01550b, Code: 0xffee0f, Value: 0x89abcdef, Width: 15,
						EOF: flags&4 != 0, Payload: []byte{0, 1, 255}})
				}
			}
		}
	}
	boundaries := len(rows)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			row := fixture{Bits: random.Uint64(), NBits: uint8(random.Intn(48)), NBytes: random.Intn(246),
				EOB: random.Uint32()&0xffff00 | uint32(random.Intn(16)), Previous: random.Intn(4), Status: random.Intn(4) / 3,
				Sink: random.Intn(4), Value: random.Uint32(), Width: uint8(random.Intn(17)),
				Code: random.Uint32()&0xffffff00 | uint32(random.Intn(17)), Length: uint16(random.Uint32()),
				EOF: i%2 == 0, Payload: make([]byte, random.Intn(12))}
			_, err := random.Read(row.Payload)
			must(err)
			rows = append(rows, row)
		}
	}
	var input bytes.Buffer
	for _, r := range rows {
		eof := 0
		if r.EOF {
			eof = 1
		}
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d %d %d %d", r.Bits, r.NBits, r.NBytes, r.Previous,
			r.EOB, r.Status, r.Sink, r.Value, r.Width, r.Code, r.Length, eof)
		for _, b := range r.Payload {
			fmt.Fprint(&input, " ", b)
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-flate-bit-writer")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-flate-bit-writer", len(rows), &input) {
		row := rows[i]
		row.Want = expected(row)
		if lean != row.Want {
			log.Fatalf("row %d %+v: got Lean %q", i, row, lean)
		}
		must(encoder.Encode(row))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_FLATE_BIT_WRITER", file.Name()))
	must(check.TestInPackage("compress/flate", "TestGoLeanBitWriter", "difftest/compress/flate/bit-writer/testdata/bit_writer_test.go"))
	fmt.Printf("%d bit writer cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(rows), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
