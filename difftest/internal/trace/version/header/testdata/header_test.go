package version_test

import (
	"bufio"
	"errors"
	"fmt"
	"internal/trace/version"
	"os"
	"strconv"
	"strings"
	"testing"
)

type scriptedWriter func([]byte) (int, error)

func (w scriptedWriter) Write(data []byte) (int, error) { return w(data) }

func TestGoLeanTraceVersion(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TRACE_VERSION_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sentinel := errors.New("fixture write failure")
	scan := bufio.NewScanner(f)
	for scan.Scan() {
		var n uint32
		var count, flag, wantedCount int
		var valid, wantedFailure bool
		if _, err := fmt.Sscan(scan.Text(), &n, &count, &flag, &valid, &wantedCount, &wantedFailure); err != nil {
			t.Fatal(err)
		}
		v := version.Version(n)
		if got := v.Valid(); got != valid {
			t.Fatalf("Version(%d).Valid() = %t, want %t", n, got, valid)
		}
		wantHeader := strings.Join([]string{"go 1.", strconv.FormatUint(uint64(n), 10), " trace\x00\x00\x00"}, "")
		calls := 0
		w := scriptedWriter(func(data []byte) (int, error) {
			calls++
			if string(data) != wantHeader {
				t.Fatalf("WriteHeader(%d) emitted %q, want %q", n, data, wantHeader)
			}
			if flag == 1 {
				return count, sentinel
			}
			return count, nil
		})
		written, err := version.WriteHeader(w, v)
		if calls != 1 || written != wantedCount || wantedFailure && err != sentinel || !wantedFailure && err != nil {
			t.Fatalf("WriteHeader(%d) calls=%d, result=(%d, %v)", n, calls, written, err)
		}
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
}
