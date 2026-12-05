package version_test

import (
	"encoding/json"
	"internal/trace/tracev2"
	"internal/trace/version"
	"os"
	"testing"
)

func TestGoLeanEventName(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_EVENT_NAME_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Version version.Version
		Event   tracev2.EventType
		Want    string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		if got := tc.Version.EventName(tc.Event); got != tc.Want {
			t.Fatalf("Version(%d).EventName(%d)=%q, Lean=%q", tc.Version, tc.Event, got, tc.Want)
		}
	}
}
