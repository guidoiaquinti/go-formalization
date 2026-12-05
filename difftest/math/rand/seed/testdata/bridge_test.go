package rand

import "fmt"

type seedProbe struct {
	args        []int64
	remaining   *int8
	before      int8
	observedOld bool
	panics      bool
}

func (s *seedProbe) Seed(seed int64) {
	s.args = append(s.args, seed)
	s.observedOld = *s.remaining == s.before
	if s.panics {
		panic("seed marker")
	}
}
func (*seedProbe) Int63() int64 { panic("unexpected Int63") }

func invokeSeed(r *Rand, seed int64) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	r.Seed(seed)
	return false
}

// GoLeanObserveRandSeed exposes the scoped native Seed observation to the external test.
func GoLeanObserveRandSeed(kind int, seed, value int64, remaining int8) (string, error) {
	var r *Rand
	if kind != 0 {
		r = &Rand{readVal: value, readPos: remaining}
	}
	var locked *lockedSource
	var rng *rngSource
	var probe *seedProbe
	switch kind {
	case 2, 3:
		probe = &seedProbe{remaining: &r.readPos, before: remaining, panics: kind == 3}
		r.src = probe
	case 4, 5:
		locked = &lockedSource{}
		if kind == 5 {
			rng = &rngSource{tap: 3, feed: 1, vec: [rngLen]int64{47}}
			locked.s = rng
		}
		r.src, r.s64 = locked, locked
	}
	panicked := invokeSeed(r, seed)
	event, state := "-", "-"
	if probe != nil {
		if len(probe.args) != 1 || !probe.observedOld || r.src != probe || r.s64 != nil {
			return "", fmt.Errorf("ordinary Seed did not invoke the original source once before reset")
		}
		event = fmt.Sprintf("seed:%d", probe.args[0])
	}
	if locked != nil {
		expected := newSource(seed)
		if locked.s == nil || *locked.s != *expected || r.src != locked || r.s64 != locked ||
			(rng != nil && locked.s != rng) {
			return "", fmt.Errorf("locked Seed did not initialize or reuse the original source")
		}
		event = fmt.Sprintf("locked:%d", seed)
	}
	if r != nil {
		state = fmt.Sprintf("%d,%d", r.readVal, r.readPos)
	}
	return fmt.Sprintf("%t:%s:%s", panicked, event, state), nil
}
