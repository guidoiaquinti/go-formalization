package cipher

import (
	"errors"
	"math"
	"testing"
)

type fallbackBlockProbe struct {
	Block
	size, calls int
}

func (b *fallbackBlockProbe) BlockSize() int {
	b.calls++
	return b.size
}

type fallbackHookProbe struct {
	*fallbackBlockProbe
	calls, nonce, tag int
	result            AEAD
	err               error
}

func (b *fallbackHookProbe) NewGCM(nonce, tag int) (AEAD, error) {
	b.calls++
	b.nonce, b.tag = nonce, tag
	return b.result, b.err
}

func TestGoLeanNewGCMFallback(t *testing.T) {
	sentinel := errors.New("fallback hook error")
	for kind := range 4 {
		for _, nonce := range []int{math.MinInt, -1, 0, 1, 12, math.MaxInt} {
			for tag := 11; tag <= 17; tag++ {
				block := &fallbackBlockProbe{size: 8}
				hook := &fallbackHookProbe{fallbackBlockProbe: block, result: &gcmFallback{}}
				var input Block = block
				if kind == 0 {
					block.size = 16
				}
				if kind >= 2 {
					input = hook
				}
				if kind == 3 {
					hook.result, hook.err = nil, sentinel
				}
				result, err := newGCMFallback(input, nonce, tag)
				calls, hooks := 0, 0
				var message string
				switch {
				case tag < 12 || tag > 16:
					message = "cipher: incorrect tag size given to GCM"
				case nonce <= 0:
					message = "cipher: the nonce can't have zero length"
				case kind >= 2:
					hooks = 1
					if result != hook.result || err != hook.err || hook.nonce != nonce || hook.tag != tag {
						t.Fatalf("kind %d nonce %d tag %d: custom outcome was not forwarded", kind, nonce, tag)
					}
				case kind == 1:
					calls, message = 1, "cipher: NewGCM requires 128-bit block cipher"
				default:
					calls = 1
					state, ok := result.(*gcmFallback)
					if !ok || err != nil || state.cipher != block || state.nonceSize != nonce || state.tagSize != tag {
						t.Fatalf("nonce %d tag %d: wrong state %v or error %v", nonce, tag, result, err)
					}
				}
				if message != "" && (result != nil || err == nil || err.Error() != message) {
					t.Fatalf("kind %d nonce %d tag %d: result %v error %v, want %q", kind, nonce, tag, result, err, message)
				}
				if block.calls != calls || hook.calls != hooks {
					t.Fatalf("kind %d nonce %d tag %d: wrong callback counts %d/%d", kind, nonce, tag, block.calls, hook.calls)
				}
			}
		}
	}
}
