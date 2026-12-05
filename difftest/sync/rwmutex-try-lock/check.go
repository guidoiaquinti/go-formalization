package main

import (
	"bytes"
	"fmt"
	"log"
	"sync"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func checkReaderAcquisition(readers int, writer bool) {
	var mutex sync.RWMutex
	for range readers {
		mutex.RLock()
	}
	if writer {
		mutex.Lock()
	}
	if got := mutex.TryRLock(); got != !writer {
		log.Fatalf("writer=%t readers=%d: TryRLock = %t", writer, readers, got)
	}
	if writer {
		if mutex.TryLock() {
			log.Fatal("failed TryRLock released the writer")
		}
		mutex.Unlock()
	} else {
		for range readers {
			mutex.RUnlock()
		}
		if mutex.TryLock() {
			log.Fatal("TryRLock did not retain an additional reader")
		}
		mutex.RUnlock()
	}
	if !mutex.TryLock() {
		log.Fatal("writer failed to acquire after releasing all holds")
	}
	mutex.Unlock()
}

func main() {
	var wire bytes.Buffer
	var expected []string
	const sentinel = -(1 << 30)
	record := func(readers int, writer bool) {
		var mutex sync.RWMutex
		for range readers {
			mutex.RLock()
		}
		count := readers
		writerBit := 0
		if writer {
			mutex.Lock()
			count = sentinel
			writerBit = 1
		}
		fmt.Fprintln(&wire, writerBit, count)

		acquired := !writer && readers == 0
		if got := mutex.TryLock(); got != acquired {
			log.Fatalf("writer=%t readers=%d: TryLock = %t, want %t", writer, readers, got, acquired)
		}
		if acquired || writer {
			if mutex.TryRLock() {
				log.Fatal("read lock succeeded while writer held the lock")
			}
			mutex.Unlock()
			count = sentinel
		} else {
			if !mutex.TryRLock() {
				log.Fatal("failed TryLock blocked new readers")
			}
			mutex.RUnlock()
			for range readers {
				if mutex.TryLock() {
					log.Fatal("writer acquired before all readers were released")
				}
				mutex.RUnlock()
			}
		}
		if !mutex.TryLock() {
			log.Fatal("writer failed to acquire after release")
		}
		mutex.Unlock()
		checkReaderAcquisition(readers, writer)
		readerCount := readers + 1
		if writer {
			readerCount = sentinel
		}
		expected = append(expected, fmt.Sprintf("%t %t %d | %t %t %d",
			acquired, acquired || writer, count, !writer, writer, readerCount))
	}
	for readers := range 17 {
		record(readers, false)
	}
	record(0, true)
	for i, got := range check.LeanRows("godiff-sync-rwmutex-try-lock", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean profiles matched per RWMutex try method\n", len(expected))
}
