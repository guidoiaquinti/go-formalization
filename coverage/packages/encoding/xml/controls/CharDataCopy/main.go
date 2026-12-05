package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"log"
)

func main() {
	var absent xml.CharData
	if absent.Copy() != nil {
		log.Fatal("copy of nil character data was nonnil")
	}
	if copied := make(xml.CharData, 0, 4).Copy(); copied == nil || len(copied) != 0 {
		log.Fatal("copy of nonnil empty character data did not preserve its shape")
	}

	storage := xml.CharData{0x11, 0, 0xff, 0x80, 0x22}
	source := storage[1:4]
	copied := source.Copy()
	if !bytes.Equal(copied, []byte{0, 0xff, 0x80}) {
		log.Fatalf("copy has bytes %x", copied)
	}
	source[0] = 0x55
	copied[2] = 0x44
	if !bytes.Equal(copied, []byte{0, 0xff, 0x44}) ||
		!bytes.Equal(storage, []byte{0x11, 0x55, 0xff, 0x80, 0x22}) {
		log.Fatalf("copy and source share mutable bytes: copy=%x storage=%x", copied, storage)
	}
	fmt.Println("Character data controls passed for nilness, bytes and two-way mutation isolation")
}
