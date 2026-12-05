package tar

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestGoLeanReviewStatAtime(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stat")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	access := time.Unix(1600000000, 0)
	modification := time.Unix(1600000031, 0)
	if err := os.Chtimes(path, access, modification); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		t.Fatalf("unexpected stat metadata %T", info.Sys())
	}
	if got := statAtime(stat); !got.Equal(access) || got.Equal(info.ModTime()) {
		t.Fatalf("statAtime = %v, want %v distinct from modification time %v", got, access, info.ModTime())
	}
}
