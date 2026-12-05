package sync_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestGoLeanRuntimeProcUnpin(t *testing.T) {
	const env = "GOLEAN_RUNTIME_PROC_UNPIN_PROFILE"
	if profile := os.Getenv(env); profile != "" {
		var depth, releases int
		if _, err := fmt.Sscanf(profile, "%d/%d", &depth, &releases); err != nil {
			t.Fatal(err)
		}
		sync.GoLeanRuntimeProcUnpinYield(depth, releases)
		return
	}
	for depth := 1; depth <= 8; depth++ {
		for _, releases := range []int{depth - 1, depth} {
			profile := strconv.Itoa(depth) + "/" + strconv.Itoa(releases)
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestGoLeanRuntimeProcUnpin$")
			cmd.Env = append(os.Environ(), env+"="+profile)
			output, err := cmd.CombinedOutput()
			cancel()
			if releases == depth {
				if err != nil {
					t.Fatalf("profile %s: unexpected failure %v\n%s", profile, err, output)
				}
			} else if err == nil || !strings.Contains(string(output), "fatal error: schedule: holding locks") {
				t.Fatalf("profile %s: expected holding-locks diagnostic, got %v\n%s", profile, err, output)
			}
		}
	}
}
