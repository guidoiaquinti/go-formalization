package base64

import (
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

type goLeanFilterResponse struct {
	data []byte
	err  error
}

type goLeanFilterReader struct {
	responses []goLeanFilterResponse
	calls     int
}

func (r *goLeanFilterReader) Read(p []byte) (int, error) {
	call := r.calls
	r.calls++
	if call >= len(r.responses) {
		return 0, io.EOF
	}
	response := r.responses[call]
	return copy(p, response.data), response.err
}

func TestGoLeanBase64Filter(t *testing.T) {
	sentinel := errors.New("scripted callback failure")
	errs := []error{nil, io.EOF, sentinel}
	// Preserve the observed public behavior separately from the contract hypothesis.
	probe := &goLeanFilterReader{responses: []goLeanFilterResponse{{[]byte("\r\n"), sentinel}}}
	n, err := NewDecoder(StdEncoding, probe).Read(make([]byte, 8))
	if n != 0 || err != io.EOF || probe.calls != 2 {
		t.Fatalf("newline-only source failure: got (%d, %v) after %d calls", n, err, probe.calls)
	}
	var rows strings.Builder
	observe := func(offset int64, firstError, secondError int, first, second []byte) {
		underlying := &goLeanFilterReader{responses: []goLeanFilterResponse{
			{first, errs[firstError]}, {second, errs[secondError]},
		}}
		filter := newlineFilteringReader{underlying}
		dst := [8]byte{165, 165, 165, 165, 165, 165, 165, 165}
		n, err := filter.Read(dst[:])
		code := -1
		for i, candidate := range errs {
			if err == candidate {
				code = i
			}
		}
		fmt.Fprintf(&rows, "%d %d %d %d", offset, firstError, secondError, len(first))
		for _, data := range [][]byte{first, second} {
			for _, b := range data {
				fmt.Fprintf(&rows, " %d", b)
			}
		}
		fmt.Fprintf(&rows, "|%d %d %d", n, code, underlying.calls)
		for _, b := range dst {
			fmt.Fprintf(&rows, " %d", b)
		}
		message := CorruptInputError(offset).Error()
		if want := fmt.Sprintf("illegal base64 data at input byte %d", offset); message != want {
			t.Fatalf("offset %d: error=%q want %q", offset, message, want)
		}
		fmt.Fprintf(&rows, " / %s\n", message)
	}
	for i, offset := range []int64{math.MinInt64, -10, -1, 0, math.MaxInt64} {
		for firstError := range errs {
			for secondError := range errs {
				observe(offset, firstError, secondError, []byte("\r\n"), []byte{byte(i), '\n', 'a'})
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			first, second := make([]byte, j%9), make([]byte, random.IntN(9))
			for _, data := range [][]byte{first, second} {
				for i := range data {
					data[i] = []byte{'\r', '\n', byte(random.Uint32())}[random.IntN(3)]
				}
			}
			observe(int64(random.Uint64()), random.IntN(3), random.IntN(3), first, second)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_BASE64_FILTER_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
