package raw

import (
	"errors"
	"internal/trace/version"
	"math/rand/v2"
	"strconv"
	"testing"
)

type textHeaderProbe struct {
	count  int
	err    error
	calls  int
	header string
}

func (p *textHeaderProbe) Write(data []byte) (int, error) {
	p.calls++
	p.header = string(data)
	return p.count, p.err
}

func TestGoLeanNewTextWriter(t *testing.T) {
	sentinel := errors.New("write failed")
	check := func(v uint32) {
		t.Helper()
		want := "Trace Go1." + strconv.FormatUint(uint64(v), 10) + "\n"
		for _, failure := range []error{nil, sentinel} {
			for _, count := range []int{0, 1, len(want)} {
				probe := &textHeaderProbe{count: count, err: failure}
				writer, err := NewTextWriter(probe, version.Version(v))
				if err != failure || probe.calls != 1 || probe.header != want {
					t.Fatalf("version %d count %d failure %v: got error %v and %d writes of %q",
						v, count, failure, err, probe.calls, probe.header)
				}
				if failure != nil {
					if writer != nil {
						t.Fatalf("version %d: writer returned with error", v)
					}
				} else if writer == nil || writer.w != probe || writer.v != version.Version(v) {
					t.Fatalf("version %d: unexpected constructed writer %+v", v, writer)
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
