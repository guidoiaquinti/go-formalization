package version_test

import (
	"encoding/json"
	"internal/trace/tracev2"
	"internal/trace/version"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanSpecs(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACE_SPECS_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Version version.Version
		Indices string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	table := tracev2.Specs()
	if len(table) != 137 {
		t.Fatalf("pinned table length %d, want 137", len(table))
	}
	for _, tc := range cases {
		got := tc.Version.Specs()
		if tc.Indices == "nil" {
			if got != nil {
				t.Fatalf("Version(%d).Specs() non-nil, want nil", tc.Version)
			}
			continue
		}
		indices := strings.Split(tc.Indices, ",")
		if len(got) != len(indices) || cap(got) != cap(table) {
			t.Fatalf("Version(%d): got length/capacity %d/%d, want %d/%d",
				tc.Version, len(got), cap(got), len(indices), cap(table))
		}
		for i, index := range indices {
			j, err := strconv.Atoi(index)
			if err != nil || j < 0 || j >= len(table) || &got[i] != &table[j] || !reflect.DeepEqual(got[i], table[j]) {
				t.Fatalf("Version(%d).Specs()[%d] does not select table entry %q", tc.Version, i, index)
			}
		}
	}
}
