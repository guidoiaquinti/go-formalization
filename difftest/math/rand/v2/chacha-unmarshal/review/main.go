package main

import (
	"encoding/binary"
	"fmt"
	"log"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type decoder func(*rand.ChaCha8, []byte) error

func pendingPrefix(data []byte) []byte {
	return append(append([]byte("readbuf:"), byte(len(data))), data...)
}

func coreEncoding(seed byte, used uint64) []byte {
	body := binary.BigEndian.AppendUint64([]byte("chacha8:"), used)
	body = append(body, make([]byte, 32)...)
	body[16] = seed
	return body
}

func coreSeed(b byte) [32]byte {
	return [32]byte{b}
}

func nativeSnapshot(value *rand.ChaCha8) []byte {
	result, err := value.MarshalBinary()
	if err != nil {
		log.Fatal(err)
	}
	return result
}

func describe(input []byte) string {
	values := make([]string, len(input))
	for i, b := range input {
		values[i] = strconv.Itoa(int(b))
	}
	return strings.Join(values, ",")
}

func output(label string, state *rand.ChaCha8, wantSnapshot []byte) string {
	if got := describe(nativeSnapshot(state)); got != describe(wantSnapshot) {
		log.Fatalf("expected stream snapshot %s, got %s", describe(wantSnapshot), got)
	}
	word := state.Uint64()
	data := make([]byte, 11)
	state.Read(data)
	return fmt.Sprintf("%s|%s|%d|%s", label, describe(wantSnapshot), word, describe(data))
}

func snapshotAfterInvalidCore(decode decoder) string {
	value := rand.NewChaCha8(coreSeed(7))
	if err := decode(value, pendingPrefix([]byte{42})); err == nil || err.Error() != "invalid ChaCha8 encoding" {
		log.Fatalf("unexpected core error %v", err)
	}
	return describe(nativeSnapshot(value))
}

func main() {
	const target = "godiff-rand-v2-chacha-unmarshal"
	committed := append(pendingPrefix([]byte{42}), coreEncoding(7, 0)...)
	if snapshotAfterInvalidCore((*rand.ChaCha8).UnmarshalBinary) != describe(committed) {
		log.Fatal("valid read buffer must commit before state decode")
	}
	atomic := func(value *rand.ChaCha8, raw []byte) error {
		snapshot := nativeSnapshot(value)
		if err := value.UnmarshalBinary(raw); err != nil {
			if restore := value.UnmarshalBinary(append(pendingPrefix(nil), snapshot...)); restore != nil {
				log.Fatal(restore)
			}
			return err
		}
		return nil
	}
	if snapshotAfterInvalidCore(atomic) == describe(committed) {
		log.Fatal("atomic rollback mutant survived pending-buffer fixture")
	}
	badFrame := []byte("readbuf:")
	boundary := coreEncoding(11, 124)
	failedPosition := coreEncoding(11, 125)
	fixtures := []struct {
		data         []byte
		wantLabel    string
		wantSnapshot []byte
	}{
		{pendingPrefix([]byte{42}), "state-error", committed},
		{badFrame, "buffer-error", coreEncoding(7, 0)},
		{failedPosition, "state-error", coreEncoding(7, 0)},
		{boundary, "ok", boundary},
	}
	var input strings.Builder
	var expected []string
	for _, fixture := range fixtures {
		fmt.Fprint(&input, "7 0 0 0 0")
		for _, b := range fixture.data {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		value := rand.NewChaCha8(coreSeed(7))
		err := value.UnmarshalBinary(fixture.data)
		label := "ok"
		if err != nil {
			switch err.Error() {
			case "invalid ChaCha8 Read buffer encoding":
				label = "buffer-error"
			case "invalid ChaCha8 encoding":
				label = "state-error"
			default:
				log.Fatalf("unexpected decoding result: %v", err)
			}
		}
		if label != fixture.wantLabel {
			log.Fatalf("Go got status %s, want %s", label, fixture.wantLabel)
		}
		expected = append(expected, output(label, value, fixture.wantSnapshot))
	}
	for i, got := range check.LeanRows(target, len(fixtures), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("Lean fixture %d got %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("ChaCha8 unmarshal control passed %d state observations and rejected atomic rollback\n", len(fixtures))
}
