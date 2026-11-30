package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log"
	"math/rand"
	randv2 "math/rand/v2"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	seed [4]uint64
	read int
	data []byte
}

func stateBytes(seed [4]uint64, used uint64) []byte {
	data := binary.BigEndian.AppendUint64([]byte("chacha8:"), used)
	for _, word := range seed {
		data = binary.LittleEndian.AppendUint64(data, word)
	}
	return data
}

func framed(size byte, data []byte, body []byte) []byte {
	buffer := append([]byte("readbuf:"), size)
	return append(append(buffer, data...), body...)
}

func main() {
	seed := [4]uint64{16, 31, 260, ^uint64(0)}
	var edges []fixture
	for _, used := range []uint64{0, 1, 31, 32, 63, 64, 95, 96, 123, 124, 125, ^uint64(0)} {
		body := stateBytes(seed, used)
		invalid := append([]byte(nil), body...)
		invalid[0] = 'x'
		for _, data := range [][]byte{nil, []byte("readbuf:"), body, body[:47], invalid,
			framed(0, nil, body), framed(1, []byte{42}, body), framed(8, make([]byte, 8), body),
			framed(9, make([]byte, 9), body), framed(8, []byte{1, 2}, nil), framed(255, nil, body),
			framed(1, []byte{42}, invalid)} {
			for _, read := range []int{0, 1, 7, 8, 9} {
				edges = append(edges, fixture{seed, read, data})
			}
		}
	}
	compare("boundaries", edges)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		cases := make([]fixture, 20_000)
		for i := range cases {
			cases[i] = sample(rng, i)
		}
		compare(fmt.Sprintf("seed=%d", seed), cases)
	}
}

func compare(label string, cases []fixture) {
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprintln(&input, encode(c))
	}
	for i, modeled := range check.LeanRows("godiff-rand-v2-chacha-unmarshal", len(cases), &input) {
		if got := native(cases[i]); modeled != got {
			log.Fatalf("%s row %d (%s): Lean = %q, Go = %q", label, i, encode(cases[i]), modeled, got)
		}
	}
	fmt.Printf("%s: %d native and Lean observations match\n", label, len(cases))
}

func sample(rng *rand.Rand, i int) fixture {
	var seed [4]uint64
	var input [4]uint64
	for j := range seed {
		seed[j], input[j] = rng.Uint64(), rng.Uint64()
	}
	body := stateBytes(input, uint64(rng.Intn(129)))
	if i%5 == 0 {
		body = body[:rng.Intn(len(body)+1)]
	}
	if i%3 != 0 {
		payload := make([]byte, rng.Intn(13))
		rng.Read(payload)
		size := byte(len(payload))
		if i%7 == 0 {
			size = byte(rng.Uint32())
		}
		body = framed(size, payload, body)
	}
	return fixture{seed, rng.Intn(17), body}
}

func encode(c fixture) string {
	out := fmt.Sprintf("%d %d %d %d %d", c.seed[0], c.seed[1], c.seed[2], c.seed[3], c.read)
	var row strings.Builder
	row.WriteString(out)
	for _, b := range c.data {
		fmt.Fprintf(&row, " %d", b)
	}
	return row.String()
}

func describe(bytes []byte) string {
	parts := make([]string, len(bytes))
	for i, b := range bytes {
		parts[i] = strconv.Itoa(int(b))
	}
	return strings.Join(parts, ",")
}

func unmarshal(c *randv2.ChaCha8, data []byte) (status string) {
	defer func() {
		if failure := recover(); failure != nil {
			r, ok := failure.(runtime.Error)
			if !ok || !strings.Contains(r.Error(), "slice bounds out of range") {
				panic(failure)
			}
			status = "panic"
		}
	}()
	err := c.UnmarshalBinary(data)
	switch {
	case err == nil:
		return "ok"
	case err.Error() == "invalid ChaCha8 Read buffer encoding":
		return "buffer-error"
	case err.Error() == "invalid ChaCha8 encoding":
		return "state-error"
	default:
		log.Fatalf("unexpected native decoding error: %v", err)
		return ""
	}
}

func native(c fixture) string {
	var seed [32]byte
	for i, word := range c.seed {
		binary.LittleEndian.PutUint64(seed[i*8:], word)
	}
	value := randv2.NewChaCha8(seed)
	value.Read(make([]byte, c.read))
	status := unmarshal(value, c.data)
	snapshot, err := value.MarshalBinary()
	if err != nil {
		log.Fatal(err)
	}
	word := value.Uint64()
	out := make([]byte, 11)
	value.Read(out)
	return fmt.Sprintf("%s|%s|%d|%s", status, describe(snapshot), word, describe(out))
}
