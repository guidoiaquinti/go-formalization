package comment

import (
	"encoding/json"
	"os"
	"testing"
)

func TestGoLeanIsStdPkg(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_DOC_IS_STD_PKG_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name []byte
		Want bool
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		if got := isStdPkg(string(c.Name)); got != c.Want {
			t.Fatalf("isStdPkg(%q) = %t, want %t", c.Name, got, c.Want)
		}
	}
}
