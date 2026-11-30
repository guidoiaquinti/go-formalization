package runtime

import "internal/chacha8rand"

// GoLeanReplayRandom runs a nonblocking test callback with an isolated
// deterministic stream. Neither the harness nor its callback may allocate
// while this thread's random state is temporarily overridden.
func GoLeanReplayRandom(seed [4]uint64, call func() uint64, out []uint64) []byte {
	after := goLeanRunRandomReplay(seed, call, out)
	return chacha8rand.Marshal(&after)
}

func goLeanRunRandomReplay(seed [4]uint64, call func() uint64, out []uint64) (after chacha8rand.State) {
	mp := acquirem()
	saved := mp.chacha8
	defer func() {
		mp.chacha8 = saved
		releasem(mp)
	}()
	mp.chacha8.Init64(seed)
	for i := range out {
		out[i] = call()
	}
	return mp.chacha8
}
