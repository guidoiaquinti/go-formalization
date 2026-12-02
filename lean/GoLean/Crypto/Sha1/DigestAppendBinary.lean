import GoLean.Crypto.Sha1.DigestReset
import GoLean.Encoding.Binary.EndianPut

namespace GoLean.Crypto.Sha1

private def bigEndian (width word : Nat) : List (BitVec 8) :=
  (GoLean.Encoding.Binary.putWord true width word (List.replicate width 0)).2

/-- Go 1.27.0 crypto/sha1/sha1.go:47–67. The receiver has five chaining
words and 64 scratch bytes. Buffered is a valid scratch prefix length. -/
def digestAppendBinary (prefixBytes : List (BitVec 8)) (state : DigestResetState) :
    List (BitVec 8) :=
  let encoded := [115, 104, 97, 1] ++ state.words.flatMap (fun w => bigEndian 4 w.toNat) ++
    state.scratch.take state.buffered ++ List.replicate (state.scratch.length - state.buffered) 0 ++
    bigEndian 8 state.length.toNat
  prefixBytes ++ encoded

theorem digestAppendBinary_preservesPrefix (prefixBytes : List (BitVec 8)) (state : DigestResetState) :
    digestAppendBinary prefixBytes state = prefixBytes ++ digestAppendBinary [] state := rfl

theorem digestAppendBinary_unbufferedIgnoresScratch (state : DigestResetState)
    (other : List (BitVec 8)) (sameSize : other.length = state.scratch.length) :
    digestAppendBinary [] {state with buffered := 0, scratch := other} =
      digestAppendBinary [] {state with buffered := 0} := by
  simp [digestAppendBinary, sameSize]

end GoLean.Crypto.Sha1
