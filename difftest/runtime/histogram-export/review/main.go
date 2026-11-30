package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode, Kind, HasPointer, Prior, Buckets, Selected int
	Count, Scalar                                    uint64
	Want                                             string
}

func main() {
	const scalar = 73
	sparse := countVector(map[int]uint64{0: 67})
	regular := countVector(map[int]uint64{81: 123})
	tail := countVector(map[int]uint64{161: 101})
	wrongTail := countVector(map[int]uint64{160: 101})
	rows := []struct {
		fixture
		wrong string
	}{
		{fixture{0, 1, 1, 2, 0, 0, 0, scalar, "true|true|true|73|0|[9,9]"}, "true|true|false|73|0|nil"},
		{fixture{0, 0, 1, 2, 0, 0, 0, scalar, "true|false|false|73|0|nil"}, "true|true|true|73|0|[9,9]"},
		{fixture{0, 1, 1, 0, 1, 0, 0, scalar, "false|true|false|73|1|[]"}, "false|true|false|73|1|nil"},
		{fixture{0, 1, 1, 3, 4, 0, 0, scalar, "false|true|true|73|4|[9,9,9]"}, "false|true|false|73|4|[0,0,0]"},
		{fixture{0, 1, 1, 3, 2, 0, 0, scalar, "false|true|false|73|2|[0]"}, "false|true|false|73|2|[9]"},
		{fixture{0, 1, 0, 2, 3, 0, 0, math.MaxUint64, "false|false|false|18446744073709551615|3|[0,0]"}, "false|false|false|0|3|[0,0]"},
		{fixture{1, 1, 1, 162, 0, 0, 67, scalar, "false|true|true|73|163|" + sparse}, "false|true|false|73|163|" + sparse},
		{fixture{1, 1, 1, 161, 0, 81, 123, scalar, "false|true|false|73|163|" + regular}, "false|true|true|73|163|" + regular},
		{fixture{1, 0, 1, 162, 0, 161, 101, scalar, "false|false|false|73|163|" + tail}, "false|false|false|73|163|" + wrongTail},
	}
	f, err := os.CreateTemp("", "golean-histogram-export-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range rows {
		must(enc.Encode(c.fixture))
		fmt.Fprintln(&input, c.Mode, c.Kind, c.HasPointer, c.Prior, c.Buckets, c.Selected, c.Count, c.Scalar)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_HISTOGRAM_EXPORT", f.Name()))
	const data = "difftest/runtime/histogram-export/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanHistogramExport", data+"export_test.go", data+"histogram_export_test.go"))
	const reviewData = "difftest/runtime/histogram-export/review/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanHistogramNilBuckets", reviewData+"nil_export_test.go", reviewData+"nil_buckets_test.go"))
	for i, got := range check.LeanRows("godiff-runtime-histogram-export", len(rows), &input) {
		if got != rows[i].Want || got == rows[i].wrong {
			log.Fatalf("row %d: got %q, want %q, alternative %q", i, got, rows[i].Want, rows[i].wrong)
		}
	}
	log.Print("9 independent Go and Lean cases rejected 9 alternatives; native nil-bucket cases passed")
}

func countVector(markers map[int]uint64) string {
	values := make([]string, 162)
	for i := range values {
		values[i] = strconv.FormatUint(markers[i], 10)
	}
	return "[" + strings.Join(values, ",") + "]"
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
