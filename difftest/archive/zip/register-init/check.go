package main

import (
	"bufio"
	"bytes"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	file, err := os.CreateTemp("", "go-lean-zip-register-init-*.txt")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	const size = 4096
	for start := 0; start < 65536; start += size {
		var input bytes.Buffer
		for method := start; method < start+size; method++ {
			fmt.Fprintln(&input, method)
		}
		for _, receipt := range check.LeanRows("godiff-zip-register-init", size, &input) {
			_, err := fmt.Fprintln(writer, receipt)
			must(err)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIP_REGISTER_INIT", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanZipRegisterInit", "difftest/archive/zip/register-init/testdata/init_test.go"))
	fmt.Println("checked all 65,536 method keys after fresh package initialization")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
