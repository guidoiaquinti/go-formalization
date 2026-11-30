package time

import "unsafe"

func GoLeanZoneUtilities(query [3]int, fields [5]int, rows [][3]int) (int, [5]string, [5]bool) {
	text := []string{"", "A", "A\x00B", "\xffA", "UTC"}
	zones := make([]zone, len(rows))
	for i, z := range rows {
		zones[i] = zone{text[z[0]], z[1], z[2] != 0}
	}
	index := findZone(zones, text[query[0]], query[1], query[2] != 0)
	var input [5]string
	for j, id := range fields {
		input[j] = text[id]
	}
	e := newParseError(input[0], input[1], input[2], input[3], input[4])
	other := newParseError(input[0], input[1], input[2], input[3], input[4])
	if e == other {
		panic("newParseError reused a receiver")
	}
	result := [5]string{e.Layout, e.Value, e.LayoutElem, e.ValueElem, e.Message}
	var copied [5]bool
	for i, s := range result {
		copied[i] = len(s) > 0 && unsafe.StringData(s) != unsafe.StringData(input[i])
	}
	return index, result, copied
}
