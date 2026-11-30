package runtime_test

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestGoLeanScavengeBitmapIndependent(t *testing.T) {
	t.Run("nativeReceipts", TestGoLeanScavengeBitmap)
	t.Run("fatal", func(t *testing.T) {
		for _, r := range []struct {
			mode, least int
			diagnostic  string
		}{
			{0, 5, "bad m value"},
			{1, 6, "min must be a non-zero power of 2"},
			{1, 256, "min too large"},
		} {
			cmd := exec.Command(os.Args[0], "-test.run=^TestGoLeanFatalScavenge$")
			cmd.Env = append(os.Environ(), fmt.Sprintf("GOLEAN_SCAVENGE_FATAL=%d %d", r.mode, r.least))
			content, err := cmd.CombinedOutput()
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 2 || !strings.Contains(string(content), "fatal error: "+r.diagnostic+"\n") {
				t.Fatalf("mode %d minimum %d: unexpected process outcome: %v: %s", r.mode, r.least, err, content)
			}
		}
	})
}
