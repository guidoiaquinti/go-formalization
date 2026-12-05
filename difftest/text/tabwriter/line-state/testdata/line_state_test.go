package tabwriter

import "testing"

func lineProfile(prior, reusable int) [][]cell {
	var lines [][]cell
	if prior >= 0 {
		lines = append(lines, make([]cell, prior, prior+1))
		for i := range lines[0] {
			lines[0][i].size = i + 1
		}
	}
	if reusable >= 0 {
		lines = append(lines, make([]cell, reusable, reusable))
		if len(lines) == 1 && prior < 0 {
			return lines[:0]
		}
		return lines[:len(lines)-1]
	}
	return lines[:len(lines):len(lines)]
}

func slotPointer(line []cell) *cell {
	if cap(line) == 0 {
		return nil
	}
	return &line[:cap(line)][0]
}

func TestGoLeanLineState(t *testing.T) {
	for prior := -1; prior <= 4; prior++ {
		for reusable := -1; reusable <= 4; reusable++ {
			for _, flushed := range []bool{false, true} {
				writer := Writer{lines: lineProfile(prior, reusable)}
				original := len(writer.lines)
				var reused *cell
				if reusable >= 0 {
					reused = slotPointer(writer.lines[:cap(writer.lines)][original])
				}
				writer.addLine(flushed)
				slot := writer.lines[original]
				wantCap := max(0, reusable)
				wantReuse := reusable >= 0
				if !flushed && prior > wantCap {
					wantCap, wantReuse = prior, false
				}
				if len(writer.lines) != original+1 || len(slot) != 0 || cap(slot) != wantCap ||
					(wantReuse && slot == nil) || (!wantReuse && wantCap == 0 && slot != nil) ||
					(reused != nil && (slotPointer(slot) == reused) != wantReuse) {
					t.Fatalf("addLine prior=%d reusable=%d flushed=%t: got slot len=%d cap=%d", prior, reusable, flushed, len(slot), cap(slot))
				}
				if prior >= 0 {
					if len(writer.lines[0]) != prior {
						t.Fatalf("addLine changed previous length from %d to %d", prior, len(writer.lines[0]))
					}
					for i, c := range writer.lines[0] {
						if c != (cell{size: i + 1}) {
							t.Fatalf("addLine changed prior cell %d to %+v", i, c)
						}
					}
				}
				for bufCap := 2; bufCap <= 5; bufCap++ {
					for widthsCap := 1; widthsCap <= 4; widthsCap++ {
						w := Writer{buf: make([]byte, 2, bufCap), pos: 1, cell: cell{size: 2, width: 1, htab: true}, endChar: 255,
							lines: lineProfile(prior, reusable), widths: make([]int, 1, widthsCap), minwidth: 9, tabwidth: 4, padding: 2, flags: Debug}
						buf, widths := &w.buf[0], &w.widths[0]
						var first []cell
						if cap(w.lines) > 0 {
							first = w.lines[:cap(w.lines)][0]
						}
						w.reset()
						if len(w.buf) != 0 || cap(w.buf) != bufCap || &w.buf[:cap(w.buf)][0] != buf ||
							w.pos != 0 || w.cell != (cell{}) || w.endChar != 0 ||
							len(w.widths) != 0 || cap(w.widths) != widthsCap || &w.widths[:cap(w.widths)][0] != widths ||
							len(w.lines) != 1 || len(w.lines[0]) != 0 || cap(w.lines[0]) != cap(first) ||
							(w.lines[0] == nil) != (first == nil) || slotPointer(w.lines[0]) != slotPointer(first) ||
							w.minwidth != 9 || w.tabwidth != 4 || w.padding != 2 || w.flags != Debug {
							t.Fatalf("reset prior=%d reusable=%d bufCap=%d widthsCap=%d: unexpected state %+v", prior, reusable, bufCap, widthsCap, w)
						}
					}
				}
			}
		}
	}
}
