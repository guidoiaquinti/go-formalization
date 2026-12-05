package cipher

import (
	"crypto/internal/fips140/aes"
	"crypto/internal/fips140/aes/gcm"
	"crypto/internal/fips140only"
	"errors"
	"math"
	"testing"
)

type dispatchBlock struct {
	Block
	size, calls int
}

func (b *dispatchBlock) BlockSize() int {
	b.calls++
	return b.size
}

type dispatchHook struct {
	*dispatchBlock
	calls, wantNonce, wantTag int
	t                         *testing.T
	token                     AEAD
	err                       error
}

func (b *dispatchHook) NewGCM(nonce, tag int) (AEAD, error) {
	b.calls++
	if nonce != b.wantNonce || tag != b.wantTag {
		b.t.Fatalf("hook received sizes %d/%d, want %d/%d", nonce, tag, b.wantNonce, b.wantTag)
	}
	if b.err != nil {
		return nil, b.err
	}
	return b.token, nil
}

func TestGoLeanGCMDispatch(t *testing.T) {
	aesBlock, err := aes.New(make([]byte, 16))
	if err != nil {
		t.Fatal(err)
	}
	hookError := errors.New("custom failure")
	for kind := range 5 {
		for _, nonce := range []int{math.MinInt, 0, 1, 12, math.MaxInt} {
			for _, tag := range []int{math.MinInt, 11, 12, 13, 14, 15, 16, 17, math.MaxInt} {
				block := &dispatchBlock{size: 16}
				token := &gcmFallback{nonceSize: nonce, tagSize: tag}
				hook := &dispatchHook{dispatchBlock: block, t: t, wantNonce: nonce, wantTag: tag, token: token}
				var selected Block = block
				switch kind {
				case 0:
					selected = aesBlock
				case 2:
					block.size = 8
				case 3, 4:
					selected = hook
					if kind == 4 {
						hook.err = hookError
					}
				}
				result, err := newGCM(selected, nonce, tag)
				var want string
				wantHook, wantBlock := 0, 0
				switch {
				case kind != 0 && fips140only.Enforced():
					want = "crypto/cipher: use of GCM with non-AES ciphers is not allowed in FIPS 140-only mode"
				case tag < 12 || tag > 16:
					want = "cipher: incorrect tag size given to GCM"
				case nonce <= 0:
					want = "cipher: the nonce can't have zero length"
				case kind == 2:
					want, wantBlock = "cipher: NewGCM requires 128-bit block cipher", 1
				case kind == 4:
					want, wantHook = "custom failure", 1
				case kind == 3:
					wantHook = 1
					if result != token {
						t.Fatal("custom AEAD identity changed")
					}
				case kind == 1:
					wantBlock = 1
					if _, ok := result.(*gcmFallback); !ok {
						t.Fatalf("fallback type %T", result)
					}
				default:
					if _, ok := result.(*gcm.GCM); !ok {
						t.Fatalf("AES type %T", result)
					}
				}
				if want != "" {
					if result != nil || err == nil || err.Error() != want || (wantHook != 0 && err != hookError) {
						t.Fatalf("kind %d sizes %d/%d: got %T, %v, want nil and %q", kind, nonce, tag, result, err, want)
					}
				} else if err != nil || result == nil || result.NonceSize() != nonce || result.Overhead() != tag {
					t.Fatalf("kind %d sizes %d/%d: got %T, %v", kind, nonce, tag, result, err)
				}
				if block.calls != wantBlock || hook.calls != wantHook {
					t.Fatalf("kind %d sizes %d/%d: got %d block and %d hook calls", kind, nonce, tag, block.calls, hook.calls)
				}
			}
		}
	}
}
