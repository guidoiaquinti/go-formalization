package sha3

import (
	fips "crypto/internal/fips140/sha3"
	"encoding/gob"
	"fmt"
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

func goLeanSHAWire(d *fips.Digest) string {
	size, rate := d.Size(), d.BlockSize()
	bytes, err := d.MarshalBinary()
	if err != nil || len(bytes) != 207 || string(bytes[:3]) != "sha" || int(bytes[4]) != rate || bytes[206] != 0 {
		panic(fmt.Sprintf("invalid absorbing digest state %x %v", bytes, err))
	}
	separator := 6
	if bytes[3] == 11 {
		separator = 1
	} else if bytes[3] != 8 {
		panic("unexpected domain")
	}
	count := int(bytes[205])
	if count >= rate {
		panic("invalid buffered size")
	}
	var parts []string
	for i, v := range bytes[5:205] {
		if i < count {
			parts = append(parts, strconv.Itoa(int(v)))
		} else if v != 0 {
			panic("unexpected buffered byte")
		}
	}
	return fmt.Sprintf("%d,%d,%d:%s", size, rate, separator, strings.Join(parts, ","))
}

func goLeanSHALink(s *SHA3) (result string) {
	defer func() {
		if p := recover(); p != nil {
			e, ok := p.(runtime.Error)
			if !ok || !strings.Contains(e.Error(), "nil pointer dereference") {
				panic(p)
			}
			result = "panic:nil"
		}
	}()
	d := fips140hash_sha3Unwrap(s)
	return fmt.Sprintf("%t:%s", d == &s.s, goLeanSHAWire(d))
}

func TestGoLeanSHA3Metadata(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_CRYPTO_SHA3_META"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	external := []func() *SHA3{New224, New256, New384, New512}
	internal := []func() *fips.Digest{fips.New224, fips.New256, fips.New384, fips.New512, fips.NewLegacyKeccak256, fips.NewLegacyKeccak512}
	for row := 0; ; row++ {
		var r goLeanSHAFixture
		if err := decoder.Decode(&r); err != nil {
			if err != io.EOF || row == 0 {
				t.Fatalf("row %d: %v", row, err)
			}
			break
		}
		fields := make([]string, 0, 18)
		for _, makeDigest := range internal {
			d := makeDigest()
			if d == makeDigest() {
				t.Fatal("constructor reused a digest")
			}
			fields = append(fields, goLeanSHAWire(d))
		}
		for _, makeDigest := range external {
			d := makeDigest()
			if d == makeDigest() {
				t.Fatal("constructor reused a wrapper")
			}
			fields = append(fields, goLeanSHAWire(&d.s))
		}
		var original SHA3
		if r.Mode != 0 {
			original = *external[r.Mode-1]()
			if n, e := original.Write(r.Input); n != len(r.Input) || e != nil {
				t.Fatalf("write %d %v", n, e)
			}
		}
		raw, s, b, reset, linked := original, original, original, original, original
		raw.init()
		size := s.Size()
		block := b.BlockSize()
		reset.Reset()
		ptr := &linked
		if r.Kind == 1 {
			ptr = nil
		}
		innerReset := raw.s
		innerReset.Reset()
		clone := raw.s.Clone()
		fields = append(fields, goLeanSHAWire(&raw.s), fmt.Sprintf("%d:%s", size, goLeanSHAWire(&s.s)),
			fmt.Sprintf("%d:%s", block, goLeanSHAWire(&b.s)), goLeanSHAWire(&reset.s), goLeanSHALink(ptr),
			goLeanSHAWire(&innerReset), fmt.Sprintf("%t:%s", clone != &raw.s, goLeanSHAWire(clone)),
			fmt.Sprintf("%d,%d", raw.s.Size(), raw.s.BlockSize()))
		clone.Reset()
		if goLeanSHAWire(&raw.s) != fields[10] {
			t.Fatal("resetting clone changed original")
		}
		wanted, _, _ := strings.Cut(r.Want, "#")
		if got := strings.Join(fields, "|"); got != wanted {
			t.Fatalf("row %d %+v: Go %q", row, r, got)
		}
	}
}
