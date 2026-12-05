package fmt

func GoLeanFmtTextHex(data []byte, width, prec, flags int) []string {
	digits := ldigits
	if flags&64 != 0 {
		digits = udigits
	}
	run := func(apply func(*fmt)) string {
		buf := buffer{':'}
		f := fmt{buf: &buf, wid: width, prec: prec, fmtFlags: fmtFlags{
			widPresent: flags&1 != 0, precPresent: flags&2 != 0, minus: flags&4 != 0,
			zero: flags&8 != 0, sharp: flags&16 != 0, space: flags&32 != 0,
		}}
		apply(&f)
		return string(buf)
	}
	return []string{
		run(func(f *fmt) { f.fmtSbx("fallback", data, digits) }),
		run(func(f *fmt) { f.fmtSbx("", data, digits) }),
		run(func(f *fmt) { f.fmtSx(string(data), digits) }),
		run(func(f *fmt) {
			f.prec, f.precPresent = 0, true
			f.fmtSx(string(data), digits)
		}),
		run(func(f *fmt) { f.fmtBx(data, digits) }),
		run(func(f *fmt) { f.fmtBx(nil, digits) }),
		run(func(f *fmt) { f.fmtBx([]byte{}, digits) }),
	}
}
