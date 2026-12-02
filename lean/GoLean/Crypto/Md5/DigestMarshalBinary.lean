import GoLean.Crypto.Md5.DigestAppendBinary

namespace GoLean.Crypto.Md5

/-- Go 1.27.0 crypto/md5/md5.go:65–67. The caller supplies no prefix.
The initial capacity affects allocation only, so the model omits it. -/
def digestMarshalBinary (state : DigestResetState) : List (BitVec 8) :=
  digestAppendBinary [] state

theorem digestMarshalBinary_emptyPrefix (state : DigestResetState) :
    digestMarshalBinary state = digestAppendBinary [] state := rfl

theorem digestMarshalBinary_initialLength :
    (digestMarshalBinary (digestReset ⟨[], List.replicate 64 0, 0, 0⟩)).length = 92 := by decide

end GoLean.Crypto.Md5
