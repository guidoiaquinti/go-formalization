package rand_test

import (
	"fmt"
	"math/rand"
	"runtime"
	"testing"
)

type globalUint32Panic struct{}

type globalUint32Source struct {
	word  int64
	draws int
	fail  bool
}

func (*globalUint32Source) Seed(int64) { panic("Uint32 unexpectedly seeded the source") }

func (s *globalUint32Source) Int63() int64 {
	s.draws++
	if s.fail {
		panic(globalUint32Panic{})
	}
	return s.word
}

type globalUint32WideSource struct{ *globalUint32Source }

func (globalUint32WideSource) Uint64() uint64 {
	panic("Uint32 unexpectedly drew from Source64.Uint64")
}

func observeGlobalUint32(t *testing.T, mode int, word int64) (result string) {
	t.Helper()
	callback := &globalUint32Source{word: word, fail: mode == 3}
	var source rand.Source = callback
	switch mode {
	case 0:
		source = nil
	case 1, 3:
	case 2:
		source = globalUint32WideSource{callback}
	default:
		t.Fatalf("unknown source mode %d", mode)
	}
	defer func() {
		if payload := recover(); payload != nil {
			switch mode {
			case 0:
				if _, ok := payload.(runtime.Error); !ok {
					t.Fatalf("expected runtime error, got %v", payload)
				}
			case 3:
				if payload != (globalUint32Panic{}) {
					t.Fatalf("Uint32 changed the callback's panic payload to %v", payload)
				}
			default:
				t.Fatalf("unexpected panic: %v", payload)
			}
			result = fmt.Sprintf("panic:%d", callback.draws)
		}
	}()
	var value uint32
	rand.GoLeanWithInstalledRand(source, func() { value = rand.Uint32() })
	return fmt.Sprintf("%d:%d", value, callback.draws)
}
