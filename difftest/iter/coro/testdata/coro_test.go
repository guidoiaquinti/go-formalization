package iter_test

import (
	"bytes"
	"fmt"
	"iter"
	"math/rand"
	"os"
	"strings"
	"testing"
)

func TestGoLeanCoro(t *testing.T) {
	var rows bytes.Buffer
	observe := func(values []int) {
		t.Helper()
		var result []string
		var token *iter.GoLeanCoro
		var sameToken bool
		token = iter.GoLeanNewcoro(func(workerToken *iter.GoLeanCoro) {
			sameToken = workerToken == token
			for _, value := range values {
				result = append(result, fmt.Sprintf("W:%d", value))
				iter.GoLeanCoroswitch(workerToken)
			}
			result = append(result, "W:return")
		})
		ranBeforeSwitch := len(result) != 0
		result = append(result, "C:new")
		for range values {
			iter.GoLeanCoroswitch(token)
			result = append(result, "C:yield")
		}
		iter.GoLeanCoroswitch(token)
		result = append(result, "C:done")
		if ranBeforeSwitch || token == nil || !sameToken {
			t.Fatalf("newcoro callback and handle: started early=%t, handle=%p, same handle=%t", ranBeforeSwitch, token, sameToken)
		}
		expected := []string{"C:new"}
		for _, value := range values {
			expected = append(expected, fmt.Sprintf("W:%d", value), "C:yield")
		}
		expected = append(expected, "W:return", "C:done")
		actual := strings.Join(result, " ")
		if actual != strings.Join(expected, " ") {
			t.Fatalf("values %v: got %q, want %v", values, actual, expected)
		}
		fmt.Fprint(&rows, len(values))
		for _, value := range values {
			fmt.Fprintf(&rows, " %d", value)
		}
		fmt.Fprintf(&rows, "|%s\n", actual)
	}
	for length := range 8 {
		observe([]int{0, 1, -1, 0, 65, -23, 1}[:length])
	}
	for _, seed := range []int64{17, 103, 2027} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			values := make([]int, random.Intn(13))
			for i := range values {
				values[i] = int(int32(random.Uint32()))
			}
			observe(values)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_ITER_CORO_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
