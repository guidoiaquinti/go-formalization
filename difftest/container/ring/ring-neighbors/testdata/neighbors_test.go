package ring

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanRingNeighbors(t *testing.T) {
	var rows strings.Builder
	for direction, step := range []func(*Ring) *Ring{(*Ring).Next, (*Ring).Prev} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("direction %d: nil receiver did not panic", direction)
				}
			}()
			step(nil)
		}()
		fmt.Fprintf(&rows, "%d 0 0 0 0|panic\n", direction)
		for next := range 4 {
			for prev := range 4 {
				for payload := range 2 {
					receiver := new(Ring)
					nodes := []*Ring{nil, receiver, new(Ring), new(Ring)}
					receiver.next, receiver.prev = nodes[next], nodes[prev]
					if payload == 1 {
						receiver.Value = receiver
					}
					originalValue := receiver.Value
					wantResult, wantNext, wantPrev := prev, next, prev
					switch {
					case next == 0:
						wantResult, wantNext, wantPrev = 1, 1, 1
					case direction == 0:
						wantResult = next
					}
					got := step(receiver)
					if got != nodes[wantResult] || receiver.next != nodes[wantNext] ||
						receiver.prev != nodes[wantPrev] || receiver.Value != originalValue {
						t.Fatalf("direction=%d next=%d prev=%d payload=%d: unexpected return or receiver state",
							direction, next, prev, payload)
					}
					fmt.Fprintf(&rows, "%d 1 %d %d %d|%d %d %d %d\n",
						direction, next, prev, payload, wantResult, wantNext, wantPrev, payload)
				}
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_RING_NEIGHBOR_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
