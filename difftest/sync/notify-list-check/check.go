package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/sync/notify-list-check/testdata/"
	if err := check.TestInPackage("sync", "TestGoLeanNotifyListCheck",
		dir+"export_test.go", dir+"check_test.go"); err != nil {
		log.Fatal(err)
	}
	expected := []string{"returned", "fatal", "fatal", "returned"}
	pointerBytes := strconv.IntSize / 8
	input := strings.NewReader(fmt.Sprintf("0 32 32\n0 31 32\n0 33 32\n1 %d %d\n", pointerBytes, 8+3*pointerBytes))
	for i, got := range check.LeanRows("godiff-sync-notify-list-check", len(expected), input) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Println("3 size relations and 1 startup layout profile matched")
}
