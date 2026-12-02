package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/fips140"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type block struct{ calls int }

func (b *block) BlockSize() int        { b.calls++; return 16 }
func (*block) Encrypt(dst, src []byte) { copy(dst, src) }
func (*block) Decrypt(dst, src []byte) { copy(dst, src) }

type customBlock struct {
	block
	hookCalls [2]int
	mode      *customMode
	iv        []byte
}

type customMode struct{}

func (*customMode) BlockSize() int             { return 16 }
func (*customMode) CryptBlocks([]byte, []byte) { panic("unexpected custom mode use") }

func (b *customBlock) NewCBCEncrypter(iv []byte) cipher.BlockMode {
	b.hookCalls[0]++
	b.iv = iv
	return b.mode
}

func (b *customBlock) NewCBCDecrypter(iv []byte) cipher.BlockMode {
	b.hookCalls[1]++
	b.iv = iv
	return b.mode
}

var constructors = [...]struct {
	run                      func(cipher.Block, []byte) cipher.BlockMode
	genericType, lengthPanic string
}{
	{cipher.NewCBCEncrypter, "*cipher.cbcEncrypter", "cipher.NewCBCEncrypter: IV length must equal block size"},
	{cipher.NewCBCDecrypter, "*cipher.cbcDecrypter", "cipher.NewCBCDecrypter: IV length must equal block size"},
}

func invoke(direction int, b cipher.Block, iv []byte) (mode cipher.BlockMode, raised any) {
	defer func() { raised = recover() }()
	return constructors[direction].run(b, iv), nil
}

func runProfile(direction, kind, length int, fips bool) string {
	generic := &block{}
	custom := &customBlock{mode: &customMode{}}
	var selected cipher.Block = generic
	switch kind {
	case 1:
		selected = custom
	case 2:
		var err error
		selected, err = aes.NewCipher(make([]byte, 16))
		if err != nil {
			log.Fatal(err)
		}
	}
	iv := make([]byte, length)
	mode, raised := invoke(direction, selected, iv)
	calls := 1
	var hooks [2]int
	var status string
	switch {
	case length != 16:
		if raised != constructors[direction].lengthPanic || mode != nil {
			log.Fatalf("wrong length did not stop construction: %v / %v", mode, raised)
		}
		status = "invalid"
	case kind == 2:
		if raised != nil || mode == nil || mode.BlockSize() != 16 {
			log.Fatalf("AES construction failed: %v / %v", mode, raised)
		}
		known, err := hex.DecodeString("66e94bd4ef8a2c3b884cfa59ca342b2e")
		if err != nil {
			log.Fatal(err)
		}
		var zero, got [16]byte
		input, want := zero[:], known
		if direction == 1 {
			input, want = want, input
		}
		mode.CryptBlocks(got[:], input)
		if !bytes.Equal(got[:], want) {
			log.Fatalf("wrong AES block: %x, want %x", got, want)
		}
		status = "aes"
	case fips:
		if raised != "crypto/cipher: use of CBC with non-AES ciphers is not allowed in FIPS 140-only mode" || mode != nil {
			log.Fatalf("FIPS dispatch: %v / %v", mode, raised)
		}
		status = "prohibited"
	case kind == 1:
		hooks[direction] = 1
		if raised != nil || mode != custom.mode || len(custom.iv) != 16 || &custom.iv[0] != &iv[0] {
			log.Fatalf("custom dispatch: %v / %v", mode, raised)
		}
		status = "custom"
	default:
		calls = 3
		if raised != nil || fmt.Sprintf("%T", mode) != constructors[direction].genericType || mode.BlockSize() != 16 {
			log.Fatalf("generic dispatch: %v / %v", mode, raised)
		}
		status = "generic"
	}
	if (kind == 0 && generic.calls != calls) || (kind == 1 && (custom.calls != calls || custom.hookCalls != hooks)) {
		log.Fatalf("wrong callback counts for kind %d and length %d", kind, length)
	}
	return status
}

func main() {
	lengths := []int{0, 15, 16, 17}
	if len(os.Args) > 1 {
		fips := os.Args[1] == "only"
		if fips140.Enforced() != fips {
			log.Fatal("unexpected FIPS mode")
		}
		for direction := range constructors {
			for kind := range 3 {
				for _, length := range lengths {
					fmt.Println(runProfile(direction, kind, length, fips))
				}
			}
		}
		return
	}
	exe, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	var wire bytes.Buffer
	var expected []string
	for fips, mode := range []string{"off", "only"} {
		child := exec.Command(exe, mode)
		child.Env = append(os.Environ(), "GODEBUG=fips140="+mode)
		out, err := child.CombinedOutput()
		if err != nil {
			log.Fatalf("FIPS %s: %v\n%s", mode, err, out)
		}
		expected = append(expected, strings.Fields(string(out))...)
		for direction := range constructors {
			for kind := range 3 {
				for _, length := range lengths {
					fmt.Fprintln(&wire, direction, length, 16, kind, fips)
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-cipher-new-cbc-encrypter", 48, &wire) {
		if len(expected) != 48 || got != expected[i] {
			log.Fatalf("profile %d: unexpected Go results %v or Lean result %q", i, expected, got)
		}
	}
	fmt.Println("48 Go and Lean CBC constructor dispatch profiles matched")
}
