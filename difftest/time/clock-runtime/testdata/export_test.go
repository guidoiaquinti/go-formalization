package time

func GoLeanClockRuntime(wall, ext uint64, duration, delta int64, mode int) ([3]uint64, int64, int64, int64, [3]uint64, bool) {
	wire := func(t Time) [3]uint64 {
		var loc uint64
		if t.loc == Local {
			loc = 2
		} else if t.loc != nil {
			loc = 3
		}
		return [3]uint64{t.wall, uint64(t.ext), loc}
	}
	current := Now()
	target := Time{wall: wall, ext: int64(ext)}
	var channel chan Time
	if mode != 0 {
		channel = make(chan Time, 1)
	}
	if mode == 2 {
		channel <- Time{}
	}
	sendTime(channel, 0, delta)
	var sent [3]uint64
	ok := false
	select {
	case got := <-channel:
		if mode == 2 {
			if got != (Time{}) || len(channel) != 0 {
				panic("full channel changed")
			}
		} else {
			sent, ok = wire(got), true
		}
	default:
		if mode == 2 {
			panic("buffered value lost")
		}
	}
	return wire(current), int64(Since(target)), int64(Until(target)), when(Duration(duration)), sent, ok
}
