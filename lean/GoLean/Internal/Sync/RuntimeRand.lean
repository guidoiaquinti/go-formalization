import Init.Data.BitVec.Basic

namespace GoLean.Internal.Sync

/-- Go 1.27.0 src/internal/sync/hashtriemap.go:723–724 links directly to
src/runtime/rand.go:163–183. Given the word produced by the runtime
generator, the linked declaration returns that word unchanged. -/
def runtimeRand (runtimeWord : BitVec 64) : BitVec 64 :=
  runtimeWord

theorem runtimeRand_preservesWord (runtimeWord : BitVec 64) :
    runtimeRand runtimeWord = runtimeWord := rfl

end GoLean.Internal.Sync
