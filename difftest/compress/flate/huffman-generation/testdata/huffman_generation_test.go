package flate

import (
	"encoding/gob"
	"fmt"
	"io"
	"math/bits"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type huffmanFixture struct {
	Bits, Bad            int
	Frequencies, Offsets []uint16
	Want                 string
}

var huffmanStale = literalNode{65534, 111}

func prepareHuffman(n int) *huffmanEncoder {
	h := newHuffmanEncoder(n)
	for i := range h.codes {
		h.codes[i] = 264
	}
	for i := range h.bitCount {
		h.bitCount[i] = 99
	}
	for i := range h.freqcache {
		h.freqcache[i] = huffmanStale
	}
	return h
}

func huffmanNumbers[T ~int32 | ~uint32 | ~int](n []T) string {
	values := make([]string, 0, len(n))
	for _, v := range n {
		values = append(values, strconv.FormatInt(int64(v), 10))
	}
	return strings.Join(values, ",")
}

func huffmanReceipt(h *huffmanEncoder) string {
	var cache []string
	for i, leaf := range h.freqcache {
		if leaf != huffmanStale {
			cache = append(cache, fmt.Sprintf("%d=%d=%d", i, leaf.literal, leaf.freq))
		}
	}
	return strings.Join([]string{huffmanNumbers(h.codes), huffmanNumbers(h.bitCount[:]), strings.Join(cache, ",")}, ";")
}

func sortedLeaves(freq []uint16) []literalNode {
	var leaves []literalNode
	for i, n := range freq {
		if n != 0 {
			leaves = append(leaves, literalNode{uint16(i), n})
		}
	}
	slices.SortFunc(leaves, func(a, b literalNode) int {
		if a.freq != b.freq {
			return int(a.freq) - int(b.freq)
		}
		return int(a.literal) - int(b.literal)
	})
	return leaves
}

func bitCountReceipt(t *testing.T, h *huffmanEncoder, leafCount, width, bad int) (result string) {
	t.Helper()
	if leafCount < 3 {
		return "-"
	}
	before := h.freqcache
	defer func() {
		if problem := recover(); problem != nil {
			if bad == 0 || fmt.Sprint(problem) != "flate: maxBits too large" || h.freqcache != before {
				panic(problem)
			}
			result = fmt.Sprint(problem)
		}
	}()
	if bad != 0 {
		width = 16
	}
	counts := h.bitCounts(h.freqcache[:leafCount], int32(width))
	return huffmanNumbers(counts) + ";" + huffmanReceipt(h)
}

func balancedLengths(count int) []int32 {
	if count <= 2 {
		return []int32{0, int32(count)}
	}
	depth := bits.Len(uint(count)) - 1
	short := 1<<(depth+1) - count
	out := make([]int32, depth+2)
	out[depth], out[depth+1] = int32(short), int32(count-short)
	return out
}

// Enumerate all complete prefix-code length allocations on the small
// alphabets. Higher weight symbols can be assigned shorter lengths without
// increasing cost, so only monotonically increasing widths need enumeration.
func optimalCost(weights []int, depth int) int {
	slices.SortFunc(weights, func(a, b int) int { return b - a })
	best := int(^uint(0) >> 1)
	var visit func(int, int, int, int)
	visit = func(index, width, slots, cost int) {
		if index == len(weights) {
			if slots == 0 {
				best = min(best, cost)
			}
			return
		}
		if cost >= best {
			return
		}
		for used := width; used <= depth; used++ {
			need := 1 << (depth - used)
			if need > slots {
				continue
			}
			if slots-need < len(weights)-index-1 {
				continue
			}
			visit(index+1, used, slots-need, cost+weights[index]*used)
		}
	}
	visit(0, 1, 1<<depth, 0)
	return best
}

func checkHuffmanCost(t *testing.T, h *huffmanEncoder, freq []uint16, limit int) {
	t.Helper()
	var weights []int
	var kraft, cost int
	for index, f := range freq {
		if f == 0 {
			if h.codes[index] != 0 {
				t.Fatal("zero frequency kept an active code")
			}
			continue
		}
		width := int(h.codes[index].len())
		if width < 1 || width > limit {
			t.Fatalf("width %d outside [1,%d]", width, limit)
		}
		kraft += 1 << (limit - width)
		cost += int(f) * width
		weights = append(weights, int(f))
	}
	if len(weights) >= 2 && kraft != 1<<limit {
		t.Fatal("generated code is incomplete")
	}
	if len(weights) > 2 && len(weights) <= 7 {
		if want := optimalCost(weights, min(limit, len(weights)-1)); cost != want {
			t.Fatalf("generated cost %d, optimum %d", cost, want)
		}
	}
}

func huffmanGenerationTrace(t *testing.T, c huffmanFixture) []string {
	t.Helper()
	size := len(c.Frequencies) + 2
	list := sortedLeaves(c.Frequencies)
	counted := prepareHuffman(size)
	copy(counted.freqcache[:], list)
	bits := bitCountReceipt(t, counted, len(list), c.Bits, c.Bad)
	assigned := prepareHuffman(size)
	assigned.assignEncodingAndSize(balancedLengths(len(list)), list)
	var sorted []string
	for _, leaf := range list {
		sorted = append(sorted, fmt.Sprintf("%d=%d", leaf.literal, leaf.freq))
	}
	encoded := prepareHuffman(size)
	encoded.generate(c.Frequencies, int32(c.Bits))
	checkHuffmanCost(t, encoded, c.Frequencies, c.Bits)
	w := newHuffmanBitWriter(io.Discard)
	w.literalEncoding, w.offsetEncoding = prepareHuffman(286), prepareHuffman(30)
	copy(w.literalFreq[:], c.Frequencies)
	copy(w.offsetFreq[:], c.Offsets)
	w.generate()
	checkHuffmanCost(t, w.literalEncoding, w.literalFreq[:literalCount], 15)
	checkHuffmanCost(t, w.offsetEncoding, w.offsetFreq[:offsetCodeCount], 15)
	return []string{bits, huffmanReceipt(assigned) + ";" + strings.Join(sorted, ","),
		huffmanReceipt(encoded), huffmanReceipt(w.literalEncoding), huffmanReceipt(w.offsetEncoding)}
}

func TestGoLeanHuffmanGeneration(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_HUFFMAN_GENERATION"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c huffmanFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d Huffman generation rows", i)
				return
			}
			t.Fatal(err)
		}
		got, want := huffmanGenerationTrace(t, c), strings.Split(c.Want, "|")
		c.Want = ""
		for op, value := range got {
			if value != want[op] {
				t.Fatalf("case %d operation %d %+v: Go got %q, Lean predicted %q", i, op, c, value, want[op])
			}
		}
	}
}
