package fips140hash

import (
	fips "crypto/internal/fips140/sha3"
	"crypto/sha256"
	"crypto/sha3"
	"crypto/sha512"
	"encoding/gob"
	"fmt"
	"hash"
	"hash/fnv"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

type goLeanSHAFixture struct {
	Mode, Kind, Callback int
	Input                []byte
	Want                 string
}

func goLeanUnwrapCatch(call func() string) (result string) {
	defer func() {
		if p := recover(); p != nil {
			if p == "constructor callback" {
				result = "panic:callback"
				return
			}
			e, ok := p.(runtime.Error)
			if !ok || !strings.Contains(e.Error(), "nil pointer dereference") {
				panic(p)
			}
			result = "panic:nil"
		}
	}()
	return call()
}

func goLeanUnwrapDigest(d *fips.Digest, embedded bool) string {
	data, err := d.MarshalBinary()
	if err != nil || len(data) != 207 || string(data[:4]) != "sha\x08" || data[206] != 0 {
		panic(fmt.Sprintf("invalid absorbing digest state %x %v", data, err))
	}
	var parts []string
	for i, b := range data[5:205] {
		if i < int(data[205]) {
			parts = append(parts, strconv.Itoa(int(b)))
		} else if b != 0 {
			panic("unexpected buffer byte")
		}
	}
	return fmt.Sprintf("%t:%d,%d,6:%s", embedded, d.Size(), d.BlockSize(), strings.Join(parts, ","))
}

func TestGoLeanSHA3Unwrap(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_CRYPTO_SHA3_META"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	factories := []func() *sha3.SHA3{sha3.New224, sha3.New256, sha3.New384, sha3.New512}
	for row := 0; ; row++ {
		var r goLeanSHAFixture
		if err := decoder.Decode(&r); err != nil {
			if err != io.EOF || row == 0 {
				t.Fatalf("row %d: %v", row, err)
			}
			break
		}
		source := new(sha3.SHA3)
		if r.Mode != 0 {
			source = factories[r.Mode-1]()
			if n, e := source.Write(r.Input); n != len(r.Input) || e != nil {
				t.Fatalf("write %d %v", n, e)
			}
		}
		if r.Kind == 1 {
			source = nil
		}
		var h hash.Hash
		switch r.Kind {
		case 0, 1:
			h = source
		case 3:
			h = sha256.New()
		case 4:
			h = sha512.New()
		case 5:
			h = fnv.New64()
		}
		direct := goLeanUnwrapCatch(func() string {
			d := sha3Unwrap(source)
			return goLeanUnwrapDigest(d, d == sha3Unwrap(source))
		})
		display := func(got hash.Hash) string {
			switch r.Kind {
			case 0, 1:
				d, ok := got.(*fips.Digest)
				if !ok {
					t.Fatalf("row %d: got %T", row, got)
				}
				return goLeanUnwrapDigest(d, d == sha3Unwrap(source))
			case 2:
				if got != nil {
					t.Fatalf("row %d: replaced nil interface", row)
				}
				return "nil"
			default:
				if got != h {
					t.Fatalf("row %d: replaced hash %T", row, h)
				}
				return fmt.Sprintf("same:%d", r.Kind)
			}
		}
		unwrapped := goLeanUnwrapCatch(func() string { return display(Unwrap(h)) })
		calls := 0
		var constructor func() hash.Hash
		if r.Callback != 2 {
			constructor = func() hash.Hash {
				calls++
				if r.Callback == 1 {
					panic("constructor callback")
				}
				return h
			}
		}
		newHash := UnwrapNew(constructor)
		if newHash == nil || calls != 0 {
			t.Fatalf("row %d: eager or missing wrapper", row)
		}
		first := goLeanUnwrapCatch(func() string { return display(newHash()) })
		second := goLeanUnwrapCatch(func() string { return display(newHash()) })
		wantCalls := 2
		if r.Callback == 2 {
			wantCalls = 0
		}
		if calls != wantCalls {
			t.Fatalf("row %d: %d callbacks, want %d", row, calls, wantCalls)
		}
		if r.Kind <= 1 && r.Callback == 0 {
			typed := UnwrapNew(func() *sha3.SHA3 { return source })
			if result := goLeanUnwrapCatch(func() string { return display(typed()) }); result != first {
				t.Fatalf("row %d: generic variant %q", row, result)
			}
		}
		_, want, _ := strings.Cut(r.Want, "#")
		if got := strings.Join([]string{direct, unwrapped, first, second}, "|"); got != want {
			t.Fatalf("row %d %+v: Go %q", row, r, got)
		}
	}
}
