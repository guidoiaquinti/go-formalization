package raw

import (
	"errors"
	"internal/trace/version"
	"math/rand/v2"
	"strconv"
	"testing"
)

type binaryHeaderProbe struct {
	count  int
	err    error
	calls  int
	header string
}

func (p *binaryHeaderProbe) Write(data []byte) (int, error) {
	p.calls++
	p.header = string(data)
	return p.count, p.err
}

func TestGoLeanNewWriter(t *testing.T) {
	sentinel := errors.New("write failed")
	check := func(v uint32) {
		t.Helper()
		want := "go 1." + strconv.FormatUint(uint64(v), 10) + " trace\x00\x00\x00"
		for _, failure := range []error{nil, sentinel} {
			for _, count := range []int{0, 1, len(want)} {
				probe := &binaryHeaderProbe{count: count, err: failure}
				writer, err := NewWriter(probe, version.Version(v))
				if err != failure || probe.calls != 1 || probe.header != want {
					t.Fatalf("version %d count %d failure %v: got error %v and %d writes of %q",
						v, count, failure, err, probe.calls, probe.header)
				}
				if writer == nil || writer.w != probe || writer.v != version.Version(v) || writer.buf != nil {
					t.Fatalf("version %d: unexpected constructed writer %+v", v, writer)
				}
				specs := version.Version(v).Specs()
				if len(writer.specs) != len(specs) ||
					(specs == nil) != (writer.specs == nil) ||
					(len(specs) > 0 && &writer.specs[0] != &specs[0]) {
					t.Fatalf("version %d: writer did not retain the version spec slice", v)
				}
			}
		}
	}
	for v := range 256 {
		check(uint32(v))
	}
	check(^uint32(0))
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 3000 {
			check(random.Uint32())
		}
	}
}
