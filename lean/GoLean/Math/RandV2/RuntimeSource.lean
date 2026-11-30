import GoLean.Math.RandV2.ChaChaStream

namespace GoLean.Math.RandV2

/-- The linkname binding calls runtime.rand, which takes the next word from
    the current thread's already initialized ChaCha8 stream. -/
def runtimeRand (state : ChaChaStream) : BitVec 64 × ChaChaStream :=
  chaCha8Uint64 state

/-- Go 1.27.0 math/rand/v2/rand.go:277 delegates to the runtime binding. -/
def runtimeSourceUint64 (state : ChaChaStream) : BitVec 64 × ChaChaStream :=
  runtimeRand state

theorem runtimeRand_draw (state : ChaChaStream) :
    runtimeRand state = chaCha8Uint64 state := rfl

theorem runtimeSourceUint64_delegates (state : ChaChaStream) :
    runtimeSourceUint64 state = runtimeRand state := rfl

end GoLean.Math.RandV2
