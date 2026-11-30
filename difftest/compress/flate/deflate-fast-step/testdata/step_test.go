package flate

import (
	"bytes"
	"io"
	"testing"
)

type fastStepProbe struct {
	count, encodes, resets int
	input                  []byte
}

func fillFastStepTokens(t *tokens, src []byte, count int) {
	t.Reset()
	if count == 0 {
		return
	}
	saved := len(src) - count
	if saved < 2 {
		emitLiterals(t, src[:count])
		return
	}
	emitLiterals(t, src[:count-1])
	t.AddMatch(uint32(saved-2), 0)
}

func (p *fastStepProbe) encode(t *tokens, src []byte) {
	p.encodes++
	p.input = src
	fillFastStepTokens(t, src, p.count)
}

func (p *fastStepProbe) reset() { p.resets++ }

func TestGoLeanDeflateFastStep(t *testing.T) {
	for _, capacity := range []int{128, 256} {
		window := bytes.Repeat([]byte{42}, capacity)
		for _, n := range []int{0, 1, 32, 33, 127, 128, 255, 256} {
			if n > capacity {
				continue
			}
			cutoff := n - n/16
			for _, count := range []int{0, max(0, cutoff-1), cutoff, min(n, cutoff+1), n} {
				for _, sync := range []bool{false, true} {
					for _, fail := range []bool{false, true} {
						checkFastStep(t, window, n, count, sync, fail)
					}
				}
			}
		}
	}
}

func checkFastStep(t *testing.T, window []byte, n, count int, sync, fail bool) {
	t.Helper()
	var out, expected bytes.Buffer
	w := newHuffmanBitWriter(&out)
	ref := newHuffmanBitWriter(&expected)
	if fail {
		w.err, ref.err = io.ErrClosedPipe, io.ErrClosedPipe
	}
	probe := &fastStepProbe{count: count}
	d := compressor{window: window, windowEnd: int32(n), sync: sync, w: w, fast: probe}
	d.tokens.AddLiteral(9)
	d.deflateFast()
	if n < len(window) && (!sync || n == 0) {
		if d.err != nil || d.windowEnd != int32(n) || d.tokens.n != 1 ||
			d.tokens.tokens[0] != 9 || probe.encodes != 0 || probe.resets != 0 || out.Len() != 0 {
			t.Fatalf("capacity %d size %d: changed idle state", len(window), n)
		}
		return
	}
	small := n < len(window) && n < 128
	src := window[:n]
	switch {
	case small && n <= 32 || !small && count == 0:
		ref.writeStoredHeader(n, false)
		ref.writeBytes(src)
	case small || count > n-n/16:
		ref.writeBlockHuff(false, src, sync)
	default:
		var tokens tokens
		fillFastStepTokens(&tokens, src, count)
		ref.writeBlockDynamic(&tokens, false, src, sync)
	}
	if d.err != ref.err || d.windowEnd != 0 || d.tokens.n != 0 ||
		(small && (probe.encodes != 0 || probe.resets != 1)) ||
		(!small && (probe.encodes != 1 || probe.resets != 0 || len(probe.input) != n ||
			&probe.input[0] != &src[0])) {
		t.Fatalf("capacity %d size %d count %d sync %t fail %t: incorrect state", len(window), n, count, sync, fail)
	}
	w.flush()
	ref.flush()
	if !bytes.Equal(out.Bytes(), expected.Bytes()) {
		t.Fatalf("capacity %d size %d count %d sync %t: got %x, want %x", len(window), n, count, sync, out.Bytes(), expected.Bytes())
	}
}
