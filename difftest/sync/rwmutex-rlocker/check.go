package main

import (
	"bytes"
	"fmt"
	"log"
	"reflect"
	"runtime"
	"sync"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func operationPanic(operation func()) (raised any) {
	defer func() { raised = recover() }()
	operation()
	return nil
}

func main() {
	var wire bytes.Buffer
	expected := []string{"adapter nil | panic | panic", "adapter 0 | 1 | 0", "adapter 1 | 2 | 1"}
	var absent *sync.RWMutex
	nilLocker := absent.RLocker()
	if nilLocker == nil || !reflect.ValueOf(nilLocker).IsNil() {
		log.Fatal("nil receiver did not yield a typed nil locker")
	}
	if _, ok := operationPanic(nilLocker.Lock).(runtime.Error); !ok {
		log.Fatal("locking a nil adapter did not raise a runtime panic")
	}
	if _, ok := operationPanic(nilLocker.Unlock).(runtime.Error); !ok {
		log.Fatal("unlocking a nil adapter did not raise a runtime panic")
	}
	fmt.Fprintln(&wire, -1)

	var mutexes [2]sync.RWMutex
	first := mutexes[0].RLocker()
	if first == mutexes[1].RLocker() {
		log.Fatal("different mutexes returned equal lockers")
	}
	for i := range mutexes {
		mutex := &mutexes[i]
		locker := mutex.RLocker()
		if locker == nil || reflect.TypeOf(locker) != reflect.TypeOf(nilLocker) || locker != mutex.RLocker() {
			log.Fatalf("mutex %d: unexpected locker type or identity", i)
		}
		for range i {
			mutex.RLock()
		}
		locker.Lock()
		for range i {
			mutex.RUnlock()
		}
		if mutex.TryLock() {
			log.Fatalf("mutex %d: writer acquired while adapter held a read lock", i)
		}
		if !mutex.TryRLock() {
			log.Fatalf("mutex %d: adapter blocked a second reader", i)
		}
		mutex.RUnlock()
		for range i {
			mutex.RLock()
		}
		locker.Unlock()
		for range i {
			if mutex.TryLock() {
				log.Fatalf("mutex %d: adapter released another read hold", i)
			}
			mutex.RUnlock()
		}
		if !mutex.TryLock() {
			log.Fatalf("mutex %d: adapter did not release its read hold", i)
		}
		mutex.Unlock()
		fmt.Fprintln(&wire, i)
	}
	for i, got := range check.LeanRows("godiff-sync-rwmutex-rlocker", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean read-lock adapter profiles matched\n", len(expected))
}
