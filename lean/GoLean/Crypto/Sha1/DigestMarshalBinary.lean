import GoLean.Crypto.Sha1.DigestAppendBinary

namespace GoLean.Crypto.Sha1

/-- Go 1.27.0 crypto/sha1/sha1.go:52–54. The caller supplies no prefix.
The initial capacity affects allocation only, so the model omits it. -/
def digestMarshalBinary (state : DigestResetState) : List (BitVec 8) :=
  digestAppendBinary [] state

theorem digestMarshalBinary_emptyPrefix (state : DigestResetState) :
    digestMarshalBinary state = digestAppendBinary [] state := rfl

theorem digestMarshalBinary_initialLength :
    (digestMarshalBinary (digestReset ⟨[], List.replicate 64 0, 0, 0⟩)).length = 96 := by decide

end GoLean.Crypto.Sha1
