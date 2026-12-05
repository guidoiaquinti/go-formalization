package comment

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

func checkMarkerType(t *testing.T, value any, wantText, wantBlock bool) {
	t.Helper()
	_, isText := value.(Text)
	_, isBlock := value.(Block)
	if isText != wantText || isBlock != wantBlock {
		t.Fatalf("%T has (Text=%v, Block=%v), want (%v, %v)", value, isText, isBlock, wantText, wantBlock)
	}
}

func observeMarker[S any](t *testing.T, rows *strings.Builder, operation, category int,
	newReceiver func() S, invoke func(S), isText bool) {
	t.Helper()
	receiver, original := newReceiver(), newReceiver()
	checkMarkerType(t, receiver, isText, !isText)
	invoke(receiver)
	if !reflect.DeepEqual(receiver, original) {
		t.Fatalf("marker %d changed the receiver in category %d", operation, category)
	}
	fmt.Fprintf(rows, "%d %d|return %d\n", operation, category, category)
}

func observeTextValue[S ~string](t *testing.T, rows *strings.Builder, operation int, invoke func(S)) {
	t.Helper()
	for n, value := range []S{"", "display\xff\x00"} {
		observeMarker(t, rows, operation, n+1, func() S { return value }, invoke, true)
	}
	var p *S
	checkMarkerType(t, p, true, false)
}

func observePointerMarker[S any](t *testing.T, rows *strings.Builder, operation int,
	invoke func(*S), populated func() *S, isText bool) {
	t.Helper()
	var value S
	checkMarkerType(t, value, false, false)
	observeMarker(t, rows, operation, 0, func() *S { return nil }, invoke, isText)
	observeMarker(t, rows, operation, 1, func() *S { return new(S) }, invoke, isText)
	observeMarker(t, rows, operation, 2, populated, invoke, isText)
}

func TestGoLeanCommentMarkers(t *testing.T) {
	var rows strings.Builder
	observeTextValue(t, &rows, 0, Plain.text)
	observeTextValue(t, &rows, 1, Italic.text)
	observePointerMarker(t, &rows, 2, (*Link).text, func() *Link {
		return &Link{Auto: true, Text: []Text{Plain("display")}, URL: "example"}
	}, true)
	observePointerMarker(t, &rows, 3, (*DocLink).text, func() *DocLink {
		return &DocLink{Text: []Text{Italic("display")}, ImportPath: "test/p", Recv: "T", Name: "M"}
	}, true)
	observePointerMarker(t, &rows, 4, (*Code).block, func() *Code {
		return &Code{Text: "data\n"}
	}, false)
	observePointerMarker(t, &rows, 5, (*Heading).block, func() *Heading {
		return &Heading{Text: []Text{Italic("title")}}
	}, false)
	observePointerMarker(t, &rows, 6, (*List).block, func() *List {
		return &List{
			Items: []*ListItem{
				{Number: "1", Content: []Block{&Paragraph{Text: []Text{Plain("item")}}}},
			},
			ForceBlankBefore: true, ForceBlankBetween: true,
		}
	}, false)
	observePointerMarker(t, &rows, 7, (*Paragraph).block, func() *Paragraph {
		return &Paragraph{Text: []Text{Plain("text")}}
	}, false)
	if err := os.WriteFile(os.Getenv("GOLEAN_DOC_COMMENT_MARKER_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
