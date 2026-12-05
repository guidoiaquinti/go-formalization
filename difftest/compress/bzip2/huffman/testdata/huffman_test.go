package bzip2

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
)

func TestGoLeanHuffman(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_BZIP2_HUFFMAN_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Mode, Depth int
		Lengths     []byte
		Codes       []struct {
			Word   uint32
			Symbol int
		}
		Word uint32
		Want string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		if tc.Mode != 0 {
			var codes []huffmanCode
			if tc.Mode == 2 {
				codes = []huffmanCode{{code: 0, value: 0}, {code: 0, value: 1}}
			}
			var tree huffmanTree
			_, err := buildHuffmanNode(&tree, codes, 0)
			if err != StructuralError(tc.Want) {
				t.Fatalf("case %d: build error %v, want %q", i, err, tc.Want)
			}
			continue
		}
		if len(tc.Lengths) == 0 {
			func() {
				defer func() {
					if got := recover(); got != "newHuffmanTree: too few symbols" {
						t.Fatalf("case %d: unexpected panic %v", i, got)
					}
				}()
				newHuffmanTree(tc.Lengths)
			}()
			continue
		}
		constructed, err := newHuffmanTree(tc.Lengths)
		if err != nil {
			t.Fatalf("case %d: %v", i, err)
		}
		codes := make([]huffmanCode, len(tc.Lengths))
		for j, item := range tc.Codes {
			depth := tc.Lengths[item.Symbol]
			codes[j] = huffmanCode{code: item.Word << (32 - depth), codeLen: depth, value: uint16(item.Symbol)}
		}
		slices.SortFunc(codes, func(a, b huffmanCode) int {
			if a.code < b.code {
				return -1
			}
			if a.code > b.code {
				return 1
			}
			return 0
		})
		direct := huffmanTree{nodes: make([]huffmanNode, len(codes))}
		root, err := buildHuffmanNode(&direct, codes, 0)
		if err != nil || root != 0 || !slices.Equal(direct.nodes, constructed.nodes) || direct.nextNode != len(codes)-1 {
			t.Fatalf("case %d: direct construction disagrees, root %d, error %v", i, root, err)
		}
		for _, tree := range []*huffmanTree{&constructed, &direct} {
			r := bitReader{bits: uint(tc.Depth), n: uint64(tc.Word)}
			symbol := tree.Decode(&r)
			if got := fmt.Sprintf("%d|%d", symbol, tc.Depth-int(r.bits)); got != tc.Want || r.Err() != nil {
				t.Fatalf("case %d buffered: got %q, want %q", i, got, tc.Want)
			}
			packed := tc.Word << (32 - tc.Depth)
			stream := []byte{byte(packed >> 24), byte(packed >> 16), byte(packed >> 8), byte(packed)}
			source := bytes.NewReader(stream)
			r = newBitReader(source)
			symbol = tree.Decode(&r)
			if got := fmt.Sprintf("%d|%d", symbol, 8*(len(stream)-source.Len())-int(r.bits)); got != tc.Want || r.Err() != nil {
				t.Fatalf("case %d refill: got %q, want %q", i, got, tc.Want)
			}
		}
	}
}
