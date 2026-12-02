package main

import (
	"crypto"
	"encoding"
	"encoding/binary"
	"fmt"
)

func main() {
	for id := crypto.Hash(0); id <= crypto.MLDSAMu; id++ {
		if id.Available() {
			fmt.Print("1 ")
		} else {
			fmt.Print("0 ")
		}
	}
	fmt.Println()
	if !crypto.MD5.Available() {
		return
	}
	first, second := crypto.MD5.New(), crypto.MD5.New()
	fmt.Printf("%T %d %d %t\n", first, first.Size(), first.BlockSize(), first != second)
	state, err := first.(encoding.BinaryMarshaler).MarshalBinary()
	if err != nil {
		panic(err)
	}
	for offset := 4; offset < 20; offset += 4 {
		fmt.Printf("%d ", binary.BigEndian.Uint32(state[offset:]))
	}
	fmt.Printf("0 %d\n", binary.BigEndian.Uint64(state[len(state)-8:]))
}
