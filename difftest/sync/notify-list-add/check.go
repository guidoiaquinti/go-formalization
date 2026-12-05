package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const count = 1 << 16
	var wire bytes.Buffer
	for i := range count {
		fmt.Fprintln(&wire, uint32(0xffff0000)|uint32(i))
	}
	const dir = "difftest/sync/notify-list-add/testdata/"
	if err := check.TestInPackage("sync", "TestGoLeanNotifyListAdd",
		dir+"export_test.go", dir+"add_test.go"); err != nil {
		log.Fatal(err)
	}
	for i, got := range check.LeanRows("godiff-sync-notify-list-add", count, &wire) {
		initial := uint32(0xffff0000) | uint32(i)
		if want := fmt.Sprintf("%d %d", initial, initial+1); got != want {
			log.Fatalf("wait=%#08x: Lean %q, want %q", initial, got, want)
		}
	}
	fmt.Printf("%d Go and Lean notify-list ticket cases matched\n", count)
}
