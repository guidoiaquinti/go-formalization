package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func verifiedRows() ([]byte, error) {
	temp, err := os.MkdirTemp("", "golean-go-types-dependency-marker-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(temp)
	path := filepath.Join(temp, "rows")
	if err := os.Setenv("GOLEAN_TYPES_DEPENDENCY_MARKER", path); err != nil {
		return nil, err
	}
	if err := check.TestInPackage("go/types", "TestGoLeanDependencyMarker", "difftest/go/types/dependency-marker/testdata/dependency_marker_test.go"); err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

func main() {
	raw, err := verifiedRows()
	if err != nil {
		log.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 42 {
		log.Fatalf("got %d Go profiles, want 42", len(lines))
	}
	for i, got := range check.LeanRows("godiff-go-types-dependency-marker", len(lines), strings.NewReader(string(raw))) {
		_, want, ok := strings.Cut(lines[i], " ")
		if !ok || got != want {
			log.Fatalf("profile %q: Lean returned %q, want %q", lines[i], got, want)
		}
	}
	fmt.Println("42 profiles agreed for go/types dependency markers (14 per exact method)")
}
