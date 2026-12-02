namespace GoLean.Crypto.Md5

structure DigestResetState where
  words : List (BitVec 32)
  scratch : List (BitVec 8)
  buffered : Nat
  length : BitVec 64

/-- Go 1.27.0 crypto/md5/md5.go:35–58. The receiver is nonnil,
with four state words and a 64-byte scratch buffer. -/
def digestReset (state : DigestResetState) : DigestResetState :=
  {state with words := [0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476], buffered := 0, length := 0}

theorem digestReset_clearsCounters (state : DigestResetState) :
    (digestReset state).buffered = 0 ∧ (digestReset state).length = 0 :=
  ⟨rfl, rfl⟩

theorem digestReset_keepsScratch (state : DigestResetState) :
    (digestReset state).scratch = state.scratch := rfl

theorem digestReset_initialWords (state : DigestResetState) :
    (digestReset state).words = [0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476] := rfl

end GoLean.Crypto.Md5
