package doc

import (
	"slices"
	"testing"
)

func TestGoLeanNoteBodiesReview(t *testing.T) {
	t.Run("empty input", func(t *testing.T) {
		if noteBodies(nil) != nil || noteBodies([]*Note{}) != nil {
			t.Fatal("empty input must return nil")
		}
	})
	t.Run("order and raw bytes", func(t *testing.T) {
		first := &Note{UID: "ignored", Body: "a\x00\xff"}
		last := &Note{Body: ""}
		notes := []*Note{first, last, first}
		want := []string{"a\x00\xff", "", "a\x00\xff"}
		got := noteBodies(notes)
		if !slices.Equal(got, want) {
			t.Fatalf("noteBodies = %q, want %q", got, want)
		}
		got[0] = "changed"
		if !slices.Equal(noteBodies(notes), want) {
			t.Fatal("returned slice changed subsequent extraction")
		}
	})
	t.Run("reached nil", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Fatal("reached nil note did not panic")
			}
		}()
		noteBodies([]*Note{{Body: "prefix"}, nil, {Body: "tail"}})
	})
}
