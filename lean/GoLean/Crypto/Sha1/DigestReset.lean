namespace GoLean.Crypto.Sha1

structure DigestResetState where
  words : List (BitVec 32)
  scratch : List (BitVec 8)
  buffered : Nat
  length : BitVec 64

/-- Go 1.27.0 crypto/sha1/sha1.go:30–109. The receiver is nonnil,
with five state words and a 64-byte scratch buffer. -/
def digestReset (state : DigestResetState) : DigestResetState :=
  {state with words := [0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476, 0xc3d2e1f0], buffered := 0, length := 0}

theorem digestReset_clearsCounters (state : DigestResetState) :
    (digestReset state).buffered = 0 ∧ (digestReset state).length = 0 :=
  ⟨rfl, rfl⟩

theorem digestReset_keepsScratch (state : DigestResetState) :
    (digestReset state).scratch = state.scratch := rfl

theorem digestReset_initialWords (state : DigestResetState) :
    (digestReset state).words = [0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476, 0xc3d2e1f0] := rfl

end GoLean.Crypto.Sha1
