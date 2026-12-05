# Independent review of `go/doc.reader.readNotes`

**Verdict: FAITHFUL**

Evidence SHA-256: `0276569469b46ca7acfbef0362bc058472375cff16fa429c6712dde85706af60`

Starts notes at anchored raw comment markers, passes each complete segment to readNote at the next marker or group end, and appends notes in encounter order. A nil group or comment panics without flushing an open note and preserves all earlier updates.

The independent native control checked consecutive markers, exact final flush and endpoints, ignored mid-comment markers, and prior writes retained after a nil-group panic. A pinned-Go source mutation omitting the final flush failed the note sequence assertion.

Same-package Go 1.27.0 darwin/arm64 and compiled Lean compared against an independent raw marker scan with pinned readNote on each segment. Fourteen fixed cases and 60,000 PCG profiles at seeds 17, 2718 and 65537, stream 0. Covers multi-note groups, group separation, invalid markers, nil groups, comments, reader and notes map, and earlier bucket append.

Reuses the pinned readNote model and projects CommentGroup.Text and source endpoints, provided independently by pinned Go for every valid contiguous group sublist. Theorems prove group composition, marker and continuation cases, and discarding an open note on nil comments. Native comparison checks result buckets, positions and earlier note identity. Allocation details, malformed comment lexemes that panic inside CommentGroup.Text, and panic payload are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/ReadNotes.lean) · [Comparison](../../../../difftest/go/doc/read-notes/check.go) · [Reviewer control](../../../../difftest/go/doc/read-notes/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=reader.readNotes
```
