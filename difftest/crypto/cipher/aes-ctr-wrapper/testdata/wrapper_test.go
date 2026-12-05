package cipher

import (
	"bytes"
	"crypto/internal/fips140/aes"
	"fmt"
	"testing"
)

func ctrWrapperCall(call func([]byte, []byte), dst, src []byte) (raised any) {
	defer func() { raised = recover() }()
	call(dst, src)
	return nil
}

func wrapperBuffers(profile int) (dst, src []byte) {
	base := bytes.Repeat([]byte{0xa5}, 34)
	source := bytes.Repeat([]byte{0x42}, 33)
	switch profile {
	case 0:
		return nil, nil
	case 1:
		return base, source
	case 2:
		return base[:16], source[:16]
	case 3:
		return base[:33], base[:33]
	case 4:
		return base[:15], source[:16]
	default:
		return base[1:], base[:33]
	}
}

func TestGoLeanAESCTRWrapper(t *testing.T) {
	block, err := aes.New(make([]byte, 16))
	if err != nil {
		t.Fatal(err)
	}
	iv := bytes.Repeat([]byte{0xff}, 16)
	for state := range 3 {
		for profile := range 6 {
			var actual, reference *aes.CTR
			if state != 0 {
				actual, reference = aes.NewCTR(block, iv), aes.NewCTR(block, iv)
				if state == 2 {
					actual.XORKeyStream(make([]byte, 7), make([]byte, 7))
					reference.XORKeyStream(make([]byte, 7), make([]byte, 7))
				}
			}
			dst, src := wrapperBuffers(profile)
			wantDst, wantSrc := wrapperBuffers(profile)
			wrapper := aesCtrWrapper{c: actual}
			got := ctrWrapperCall(wrapper.XORKeyStream, dst, src)
			want := ctrWrapperCall(reference.XORKeyStream, wantDst, wantSrc)
			shouldPanic := state == 0 || profile >= 4
			if (got != nil) != shouldPanic || fmt.Sprint(got) != fmt.Sprint(want) ||
				!bytes.Equal(dst, wantDst) || !bytes.Equal(src, wantSrc) {
				t.Fatalf("state %d profile %d: unexpected forwarding result, panic %v, want %v", state, profile, got, want)
			}
			if state != 0 {
				next, wantNext := make([]byte, 25), make([]byte, 25)
				wrapper.XORKeyStream(next, next)
				reference.XORKeyStream(wantNext, wantNext)
				if !bytes.Equal(next, wantNext) {
					t.Fatalf("state %d profile %d: wrapped stream position changed", state, profile)
				}
			}
		}
	}
}
