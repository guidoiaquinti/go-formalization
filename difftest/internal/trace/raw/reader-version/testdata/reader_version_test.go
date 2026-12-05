package raw

import (
	"internal/trace/version"
	"math/rand/v2"
	"testing"
)

func TestGoLeanReaderVersion(t *testing.T) {
	check := func(v uint32) {
		t.Helper()
		reader := Reader{v: version.Version(v)}
		if got := reader.Version(); uint32(got) != v {
			t.Fatalf("Reader.Version() = %d, stored version = %d", got, v)
		}
		textReader := TextReader{v: version.Version(v)}
		if got := textReader.Version(); uint32(got) != v {
			t.Fatalf("TextReader.Version() = %d, stored version = %d", got, v)
		}
	}
	for v := range 256 {
		check(uint32(v))
	}
	check(1 << 31)
	check(^uint32(0))
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			check(random.Uint32())
		}
	}
}
