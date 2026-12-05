package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var captureBuffer []byte

//go:noinline
func stackLeaf() int { return runtime.Stack(captureBuffer, false) }

//go:noinline
func stackOuter() int { return stackLeaf() }

func byteRow(buf []byte) string {
	var row strings.Builder
	for _, b := range buf {
		row.WriteByte(' ')
		row.WriteString(strconv.Itoa(int(b)))
	}
	return row.String()
}

// Every capture uses the same invocation PCs and goroutine. The independently
// checked complete trace serves as the byte oracle for each smaller write.
func stackRows(input *strings.Builder, wants *[]string) error {
	const maxSize = 4096
	var complete []byte
	var completeRow string
	var capacities []int
	for phase := 0; ; phase++ {
		size := maxSize
		if phase > 0 {
			if phase > len(capacities) {
				break
			}
			size = capacities[phase-1]
		}
		backing := bytes.Repeat([]byte{0xff}, maxSize+1)
		captureBuffer = backing[:size]
		if phase == 1 {
			captureBuffer = nil
		}
		n := stackOuter()
		captureBuffer = nil
		if phase == 0 {
			if n <= 0 || n >= maxSize {
				return fmt.Errorf("full trace length %d does not fit", n)
			}
			complete = append([]byte(nil), backing[:n]...)
			completeRow = byteRow(complete)
			text := string(complete)
			leaf, outer := strings.Index(text, "\nmain.stackLeaf()"), strings.Index(text, "\nmain.stackOuter()")
			header, _, _ := strings.Cut(text, "\n")
			if !strings.HasPrefix(header, "goroutine ") || !strings.HasSuffix(header, " [running]:") ||
				leaf < 0 || outer <= leaf || strings.Count(text, "\ngoroutine ") != 0 {
				return fmt.Errorf("unexpected current-goroutine trace: %q", text)
			}
			for size := 0; size <= n+1; size++ {
				capacities = append(capacities, size)
			}
			// A second zero-length case uses a nonnil buffer.
			capacities = append(capacities, 0)
		}
		length := min(size, len(complete))
		if n != length || !bytes.Equal(backing[:n], complete[:length]) {
			return fmt.Errorf("Stack at capacity %d returned %d bytes, want exact prefix of length %d", size, n, length)
		}
		for _, tail := range backing[n:] {
			if tail != 0xff {
				return fmt.Errorf("Stack at capacity %d changed an unwritten byte", size)
			}
		}
		fmt.Fprintf(input, "s %d%s\n", size, completeRow)
		*wants = append(*wants, strconv.Itoa(length)+byteRow(complete[:length]))
	}
	return nil
}

func run() error {
	var input strings.Builder
	var wants []string
	if err := stackRows(&input, &wants); err != nil {
		return err
	}
	stackCases := len(wants)
	traces := []string{"U", "LU", "LLUU", "LLLUUU", "LULU", "ULLUUU", "LLUULU", "UU"}
	if err := os.Setenv("GOLEAN_RUNTIME_THREAD_TRACES", strings.Join(traces, " ")); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_RUNTIME_THREAD_TRACES")
	const dir = "difftest/runtime/stack-thread/testdata/"
	if err := check.TestInPackage("runtime", "TestGoLeanThreadLocks", dir+"export_test.go", dir+"thread_test.go"); err != nil {
		return err
	}
	for _, trace := range traces {
		depth := 0
		for _, op := range trace {
			fmt.Fprintf(&input, "%c %d\n", op, depth)
			if op == 'L' {
				depth++
			} else if depth > 0 {
				depth--
			}
			wants = append(wants, fmt.Sprintf("%d %t", depth, depth > 0))
		}
	}
	for i, got := range check.LeanRows("godiff-runtime-stack-thread", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("row %d: Lean = %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d deterministic stack buffers and %d thread-lock steps.\n",
		stackCases, len(wants)-stackCases)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
