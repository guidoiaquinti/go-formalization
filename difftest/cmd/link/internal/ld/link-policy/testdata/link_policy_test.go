package ld

import (
	"bufio"
	"fmt"
	"internal/buildcfg"
	"internal/platform"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runLinkMode(ctxt *Link) (failure any) {
	defer func() { failure = recover() }()
	determineLinkMode(ctxt)
	return nil
}

func TestGoLeanLinkerLinkPolicy(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_LINKER_LINK_POLICY"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	diag, err := os.CreateTemp(filepath.Dir(file.Name()), "diagnostic-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(diag.Name())
	defer diag.Close()
	oldOS, oldArch := buildcfg.GOOS, buildcfg.GOARCH
	oldH, oldM, oldA := *flagH, *flagMsan, *flagAsan
	oldC, oldObject, oldUnknown := iscgo, externalobj, unknownObjFormat
	oldFailed, oldPref, oldErrors, oldStderr := dynimportfail, preferlinkext, nerrors, os.Stderr
	oldEnv, envSet := os.LookupEnv("GO_EXTLINK_ENABLED")
	defer func() {
		buildcfg.GOOS, buildcfg.GOARCH = oldOS, oldArch
		*flagH, *flagMsan, *flagAsan = oldH, oldM, oldA
		iscgo, externalobj, unknownObjFormat = oldC, oldObject, oldUnknown
		dynimportfail, preferlinkext, nerrors, os.Stderr = oldFailed, oldPref, oldErrors, oldStderr
		if envSet {
			_ = os.Setenv("GO_EXTLINK_ENABLED", oldEnv)
		} else {
			_ = os.Unsetenv("GO_EXTLINK_ENABLED")
		}
	}()
	*flagH = true
	os.Stderr = diag
	var diagOffset int64
	add := func(target platform.OSArch, build, initial, env, mask int) {
		t.Helper()
		buildcfg.GOOS, buildcfg.GOARCH = target.GOOS, target.GOARCH
		if err := os.Setenv("GO_EXTLINK_ENABLED", []string{"0", "1", "auto"}[env]); err != nil {
			t.Fatal(err)
		}
		bit := func(n uint) bool { return mask&(1<<n) != 0 }
		*flagMsan, *flagAsan, iscgo, unknownObjFormat, externalobj = bit(0), bit(1), bit(2), bit(4), bit(6)
		dynimportfail, preferlinkext = nil, nil
		if bit(5) {
			dynimportfail = []string{"one/pkg", "two/pkg"}
		}
		if bit(7) {
			preferlinkext = []string{"preferred/pkg"}
		}
		ctxt := &Link{Target: Target{BuildMode: BuildMode(build), LinkMode: LinkMode(initial), linkShared: bit(3)}}
		needed, reason := mustLinkExternal(ctxt)
		if needed != (reason != "") {
			t.Fatal("external-link requirement and its reason disagree")
		}
		nerrors = 0
		failure := runLinkMode(ctxt)
		fatal := ""
		end, err := diag.Seek(0, io.SeekCurrent)
		if err != nil {
			t.Fatal(err)
		}
		if failure != nil {
			if failure != "error" || nerrors != 1 || end <= diagOffset {
				t.Fatalf("unexpected fatal action %v with %d errors", failure, nerrors)
			}
			data := make([]byte, end-diagOffset)
			if _, err := diag.ReadAt(data, diagOffset); err != nil {
				t.Fatal(err)
			}
			fatal = strings.TrimSuffix(strings.TrimPrefix(string(data), os.Args[0]+": "), "\n")
		} else if end != diagOffset || nerrors != 0 {
			t.Fatal("unexpected error diagnostic without fatal action")
		}
		diagOffset = end
		fmt.Fprintf(out, "%d %d %d %d %d", len(target.GOOS), build, initial, env, mask)
		for _, field := range []string{target.GOOS, target.GOARCH} {
			for _, b := range []byte(field) {
				fmt.Fprintf(out, " %d", b)
			}
		}
		fmt.Fprintf(out, "\t%s|%d|%s\n", reason, ctxt.LinkMode, fatal)
	}
	profiles := []platform.OSArch{
		{GOOS: "darwin", GOARCH: "arm64"}, {GOOS: "linux", GOARCH: "amd64"},
		{GOOS: "android", GOARCH: "amd64"}, {GOOS: "android", GOARCH: "arm64"},
		{GOOS: "ios", GOARCH: "arm64"}, {GOOS: "aix", GOARCH: "ppc64"},
		{GOOS: "linux", GOARCH: "mips"}, {GOOS: "dragonfly", GOARCH: "amd64"},
		{GOOS: "wasip1", GOARCH: "wasm"}, {GOOS: "freebsd", GOARCH: "amd64"},
	}
	for _, profile := range profiles {
		for build := range 7 {
			for initial := range 3 {
				for env := range 3 {
					for _, mask := range []int{0, 1, 2, 4, 8, 16, 32, 64, 68, 128, 132, 255} {
						add(profile, build, initial, env, mask)
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			target := platform.List[random.IntN(len(platform.List))]
			add(target, random.IntN(8), random.IntN(4), random.IntN(3), random.IntN(256))
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
