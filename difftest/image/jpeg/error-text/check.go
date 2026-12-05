package main

import (
	"bytes"
	"fmt"
	"image/jpeg"
	"log"
	"math/rand/v2"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var input bytes.Buffer
	var messages []string
	add := func(message string) {
		input.WriteByte('0')
		for i := 0; i < len(message); i++ {
			fmt.Fprintf(&input, " %d", message[i])
		}
		input.WriteByte('\n')
		messages = append(messages, message)
	}
	for _, message := range []string{"", "progressive scan", "invalid JPEG format: ", "unsupported JPEG feature: ", "色空間", "\xff\x00\r\n\x80"} {
		add(message)
	}
	for value := range 256 {
		add(string([]byte{byte(value)}))
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			message := make([]byte, random.IntN(33))
			for i := range message {
				message[i] = byte(random.Uint32())
			}
			add(string(message))
		}
	}

	for i, result := range check.LeanRows("godiff-jpeg-error-text", len(messages), &input) {
		message := messages[i]
		format := jpeg.FormatError(message).Error()
		unsupported := jpeg.UnsupportedError(message).Error()
		want := fmt.Sprintf("%x|%x", "invalid JPEG format: "+message, "unsupported JPEG feature: "+message)
		if got := fmt.Sprintf("%x|%x", format, unsupported); got != want || result != want {
			log.Fatalf("case %d, input %x: Go %s, Lean %s, expected %s", i, message, got, result, want)
		}
	}
	fmt.Printf("Go and Lean matched both JPEG error messages on %d inputs each\n", len(messages))
}
