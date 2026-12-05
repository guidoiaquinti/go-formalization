package main

import (
	"bytes"
	"fmt"
	"hash"
	"hash/fnv"
	"log"
)

func write(h hash.Hash, data []byte) error {
	n, err := h.Write(data)
	if err != nil || n != len(data) {
		return fmt.Errorf("Write = (%d, %v), want (%d, nil)", n, err, len(data))
	}
	return nil
}

func checkClone(h hash.Hash, clone func() (hash.Cloner, error)) error {
	before := h.Sum(nil)
	copied, err := clone()
	if err != nil || copied == nil {
		return fmt.Errorf("Clone returned an absent digest or error: %v", err)
	}
	if !bytes.Equal(h.Sum(nil), before) || !bytes.Equal(copied.Sum(nil), before) {
		return fmt.Errorf("Clone failed to copy and preserve the accumulator")
	}

	if err := write(h, []byte{0x80}); err != nil {
		return err
	}
	changed := h.Sum(nil)
	if bytes.Equal(changed, before) {
		return fmt.Errorf("receiver mutation did not change the test state")
	}
	if !bytes.Equal(copied.Sum(nil), before) {
		return fmt.Errorf("receiver mutation changed the clone")
	}
	if err := write(copied, []byte{0xff}); err != nil {
		return err
	}
	if bytes.Equal(copied.Sum(nil), before) || !bytes.Equal(h.Sum(nil), changed) {
		return fmt.Errorf("clone mutation failed or changed the original")
	}
	return nil
}

func main() {
	variants := []struct {
		name string
		new  func() hash.Hash
	}{
		{"sum32", func() hash.Hash { return fnv.New32() }},
		{"sum32a", func() hash.Hash { return fnv.New32a() }},
		{"sum64", func() hash.Hash { return fnv.New64() }},
		{"sum64a", func() hash.Hash { return fnv.New64a() }},
		{"sum128", fnv.New128},
		{"sum128a", fnv.New128a},
	}
	for _, v := range variants {
		h := v.new()
		if err := write(h, []byte("clone review")); err != nil {
			log.Fatalf("%s setup: %v", v.name, err)
		}
		cloner := h.(hash.Cloner)
		if err := checkClone(h, cloner.Clone); err != nil {
			log.Fatalf("%s: %v", v.name, err)
		}
		alias := func() (hash.Cloner, error) { return cloner, nil }
		if err := checkClone(h, alias); err == nil || err.Error() != "receiver mutation changed the clone" {
			log.Fatalf("%s alias mutant: got %v, want the clone to change with the receiver", v.name, err)
		}
		fmt.Printf("%s: clone passed; alias mutant rejected\n", v.name)
	}
}
