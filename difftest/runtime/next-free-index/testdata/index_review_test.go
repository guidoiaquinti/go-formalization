package runtime_test

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

const nextFreeFatalChild = "GOLEAN_NEXT_FREE_FATAL_CHILD"

func TestGoLeanNextFreeIndexReview(t *testing.T) {
	if os.Getenv(nextFreeFatalChild) == "1" {
		runtime.GoLeanNextFreeIndex(5, 3, 0, &[128]uint8{})
		t.Fatal("nextFreeIndex returned from invalid state")
	}
	if runtime.GoLeanNextFreeLimit != 1024 {
		t.Fatalf("native limit = %d, model expects 1024", runtime.GoLeanNextFreeLimit)
	}
	f, err := os.Open(os.Getenv("GOLEAN_NEXT_FREE_REVIEW"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decoder := gob.NewDecoder(f)
	var count int
	if err := decoder.Decode(&count); err != nil || count != 10 {
		t.Fatalf("invalid row count %d: %v", count, err)
	}
	totalFatal := 0
	for i := range count {
		var row struct {
			First, Limit uint16
			Cache        uint64
			Bytes        [128]uint8
			Want         string
		}
		if err := decoder.Decode(&row); err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		if strings.HasPrefix(row.Want, "fatal error:") {
			if row.First != 5 || row.Limit != 3 || row.Cache != 0 {
				t.Fatalf("unexpected fatal fixture %+v", row)
			}
			executable, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			command := exec.Command(executable, "-test.run=^TestGoLeanNextFreeIndexReview$")
			command.Env = append(os.Environ(), nextFreeFatalChild+"=1", "GOTRACEBACK=none")
			output, err := command.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 2 || !strings.HasPrefix(string(output), row.Want+"\n") {
				t.Fatalf("row %d: expected fatal %q, got %v, %q", i, row.Want, err, output)
			}
			totalFatal++
			continue
		}
		result, index, cache := runtime.GoLeanNextFreeIndex(row.First, row.Limit, row.Cache, &row.Bytes)
		if got := fmt.Sprintf("%d %d %d", result, index, cache); got != row.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, row, got, row.Want)
		}
	}
	if totalFatal != 1 {
		t.Fatalf("expected one fatal row, got %d", totalFatal)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		t.Fatalf("expected end of rows: %v", err)
	}
}
