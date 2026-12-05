package unicode

func GoLeanRangeHelper(values []int64) (result string) {
	defer func() {
		if recover() != nil {
			result = "panic"
		}
	}()
	mode, r, offset, count := values[0], values[1], values[2], values[3]
	var table RangeTable
	for i, fields := 0, values[4:]; len(fields) > 0; i, fields = i+1, fields[3:] {
		lo, hi, stride := fields[0], fields[1], fields[2]
		if mode == 0 || mode == 2 && int64(i) < count {
			table.R16 = append(table.R16, Range16{uint16(lo), uint16(hi), uint16(stride)})
		} else {
			table.R32 = append(table.R32, Range32{uint32(lo), uint32(hi), uint32(stride)})
		}
	}
	var got bool
	switch mode {
	case 0:
		got = is16(table.R16, uint16(r))
	case 1:
		got = is32(table.R32, uint32(r))
	case 2:
		if count < 0 {
			got = isExcludingLatin(nil, rune(r))
		} else {
			table.LatinOffset = int(offset)
			got = isExcludingLatin(&table, rune(r))
		}
	}
	if got {
		return "true"
	}
	return "false"
}
