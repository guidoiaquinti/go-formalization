package time

func GoLeanTransitionRule(input string, year int, fields [5]int, offset int) ([5]int, string, bool, int) {
	r, s, ok := tzsetRule(input)
	given := rule{kind: ruleKind(fields[0]), day: fields[1], week: fields[2], mon: fields[3], time: fields[4]}
	return [5]int{int(r.kind), r.day, r.week, r.mon, r.time}, s, ok, tzruleTime(year, given, offset)
}

func GoLeanTZSelection(input string, last, sec int64) (string, int, int64, int64, bool, bool) {
	return tzset(input, last, sec)
}
