package flate

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"testing"
)

func TestGoLeanDeflateLazy(t *testing.T) {
	input, err := os.Open(os.Getenv("GOLEAN_DEFLATE_LAZY_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	scanner := bufio.NewScanner(input)
	var output bytes.Buffer
	state := new(advancedState)
	d := compressor{state: state, window: make([]byte, 2*windowSize), w: newHuffmanBitWriter(&output)}
	for row := 1; scanner.Scan(); row++ {
		var index, windowEnd, insert, level, wantInsert int32
		var sync, pending bool
		if _, err := fmt.Sscan(scanner.Text(), &index, &windowEnd, &insert, &sync, &level, &pending, &wantInsert); err != nil {
			t.Fatalf("row %d: %v", row, err)
		}
		d.compressionLevel = levels[level]
		d.windowEnd, d.sync, d.byteAvailable = windowEnd, sync, pending
		state.index, state.maxInsertIndex = index, insert
		state.length, state.offset, state.literalCounter = 5, 1, 17
		d.deflateLazy()
		if state.index != index || state.maxInsertIndex != wantInsert ||
			d.windowEnd != windowEnd || d.byteAvailable != pending ||
			state.length != 5 || state.offset != 1 || state.literalCounter != 17 ||
			d.tokens.n != 0 || d.h != nil || d.err != nil || output.Len() != 0 {
			t.Fatalf("row %d (%s): index=%d, maxInsertIndex=%d, pending=%t, tokens=%d, err=%v, output=%x",
				row, scanner.Text(), state.index, state.maxInsertIndex, d.byteAvailable, d.tokens.n, d.err, output.Bytes())
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
