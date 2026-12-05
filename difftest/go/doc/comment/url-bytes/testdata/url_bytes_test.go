package comment

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanURLBytes(t *testing.T) {
	expected, err := os.ReadFile(os.Getenv("GOLEAN_DOC_COMMENT_URL_BYTES_ORACLE"))
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSuffix(string(expected), "\n"), "\n")
	if len(rows) != 256 {
		t.Fatalf("got %d oracle rows, want 256", len(rows))
	}
	for i, want := range rows {
		c := byte(i)
		got := fmt.Sprintf("%t %t %t", isHost(c), isPunct(c), isPath(c))
		if got != want {
			t.Fatalf("byte %#02x: Go memberships = %q, want %q", i, got, want)
		}
	}
}
