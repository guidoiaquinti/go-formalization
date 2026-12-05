package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	const chunk = 10 << 20
	const start int64 = math.MaxInt64 - 1
	const next int64 = math.MinInt64 + chunk - 2
	stream := fmt.Sprintf("0 %d 0", chunk+2)
	at := fmt.Sprintf("1 %d %d", chunk+2, start)
	script := fmt.Sprintf("%d 0 2 0", chunk)
	wants := []string{
		fmt.Sprintf("0 %d %d 0 2 0", chunk+2, chunk),
		fmt.Sprintf("0 %d %d %d 2 %d", chunk+2, chunk, start, next),
	}

	dir, err := os.MkdirTemp("", "golean-saferio-read-data-review-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "profiles")
	profiles := fmt.Sprintf("%s 2 %s | %s\n%s 2 %s | %s\n",
		stream, script, wants[0], at, script, wants[1])
	if err := os.WriteFile(path, []byte(profiles), 0o600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_SAFERIO_READ_DATA_INPUT", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_SAFERIO_READ_DATA_INPUT")
	if err := check.TestInPackage("internal/saferio", "TestGoLeanReadData",
		"difftest/internal/saferio/read-data/testdata/probe_test.go"); err != nil {
		return err
	}

	input := fmt.Sprintf("0 %d %d 0 %s\n1 %d %d %d %s\n",
		strconv.IntSize, chunk+2, script, strconv.IntSize, chunk+2, start, script)
	for i, got := range check.LeanRows("godiff-internal-saferio-read-data", len(wants), strings.NewReader(input)) {
		if got != wants[i] {
			return fmt.Errorf("review case %d got %q, want %q", i, got, wants[i])
		}
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
