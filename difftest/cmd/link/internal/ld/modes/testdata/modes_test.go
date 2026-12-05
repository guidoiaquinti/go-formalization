package ld

import (
	"bufio"
	"fmt"
	"internal/buildcfg"
	"internal/platform"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func modeBytes(err error) string {
	if err == nil {
		return "[]"
	}
	data := []byte(err.Error())
	parts := make([]string, len(data))
	for i, b := range data {
		parts[i] = strconv.Itoa(int(b))
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func TestGoLeanLinkerModes(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_LINKER_MODES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	oldOS, oldArch := buildcfg.GOOS, buildcfg.GOARCH
	defer func() { buildcfg.GOOS, buildcfg.GOARCH = oldOS, oldArch }()
	profiles := append(append([]platform.OSArch{}, platform.List...),
		platform.OSArch{GOOS: "unknown", GOARCH: "amd64"},
		platform.OSArch{GOOS: "linux", GOARCH: "unknown"})
	tokens := []string{"exe", "pie", "c-archive", "c-shared", "shared", "plugin", "auto", "internal", "external",
		"", "EXE", "archive", "default", "exe ", "é\x00\xff\""}
	add := func(target platform.OSArch, b, l uint8, s string) {
		t.Helper()
		buildcfg.GOOS, buildcfg.GOARCH = target.GOOS, target.GOARCH
		build, link := BuildMode(b), LinkMode(l)
		bStr, lStr := build.String(), link.String()
		bErr, lErr := build.Set(s), link.Set(s)
		if (s == "" && (uint8(build) != b || uint8(link) != l)) ||
			(s == "exe" && target.GOARCH == "arm64" && (target.GOOS == "darwin" || target.GOOS == "windows") &&
				(build != BuildModePIE || bErr != nil)) {
			t.Fatalf("receiver transition failed for %q on %+v", s, target)
		}
		fmt.Fprintf(out, "%d %d %d %d", b, l, len(target.GOOS), len(target.GOARCH))
		for _, field := range []string{target.GOOS, target.GOARCH, s} {
			for _, b := range []byte(field) {
				fmt.Fprintf(out, " %d", b)
			}
		}
		fmt.Fprintf(out, "\t%s|%s|%d:%s|%d:%s\n", bStr, lStr, build, modeBytes(bErr), link, modeBytes(lErr))
	}
	for i := range 256 {
		add(platform.OSArch{GOOS: "darwin", GOARCH: "arm64"}, uint8(i), uint8(i), "")
	}
	for _, profile := range profiles {
		for _, token := range tokens {
			for state := range 8 {
				add(profile, uint8(state), uint8(state), token)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			s := tokens[random.IntN(len(tokens))]
			if random.IntN(2) == 0 {
				data := make([]byte, random.IntN(12))
				for i := range data {
					data[i] = byte(random.Uint32())
				}
				s = string(data)
			}
			add(profiles[random.IntN(len(profiles))], uint8(random.Uint32()), uint8(random.Uint32()), s)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
