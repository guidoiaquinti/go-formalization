import GoLean.Crypto.Internal.Fips140.Aes.EncryptBlockInternal

namespace GoLean.Crypto.Internal.Fips140.Aes

/-- Go 1.27.0 crypto/internal/fips140/aes/aes.go:96–109.
Overlap refers to the first sixteen bytes of each buffer. The service indicator
becomes false before any validation or backend call. -/
def blockEncrypt
    (backend : α → List (BitVec 8) → List (BitVec 8) → β)
    (block : α) (dst src : List (BitVec 8)) (inexactOverlap : Bool) :
    Except String β × Bool :=
  if src.length < 16 then (.error "crypto/aes: input not full block", false)
  else if dst.length < 16 then (.error "crypto/aes: output not full block", false)
  else if inexactOverlap then (.error "crypto/aes: invalid buffer overlap", false)
  else (.ok (backend block dst src), false)

theorem blockEncrypt_shortInput
    (backend : α → List (BitVec 8) → List (BitVec 8) → β)
    (block : α) (dst src : List (BitVec 8)) (overlap : Bool) (short : src.length < 16) :
    blockEncrypt backend block dst src overlap = (.error "crypto/aes: input not full block", false) := by
  simp [blockEncrypt, short]

theorem blockEncrypt_dispatch
    (backend : α → List (BitVec 8) → List (BitVec 8) → β)
    (block : α) (dst src : List (BitVec 8)) (dstFits : 16 ≤ dst.length) (srcFits : 16 ≤ src.length) :
    blockEncrypt backend block dst src false = (.ok (backend block dst src), false) := by
  simp [blockEncrypt, Nat.not_lt_of_ge srcFits, Nat.not_lt_of_ge dstFits]

/-- Go 1.27.0 crypto/internal/fips140/aes/aes.go:111–124 uses the same
validation and indicator behavior with the decryption backend. -/
def blockDecrypt := @blockEncrypt

theorem blockDecrypt_shortInput
    (backend : α → List (BitVec 8) → List (BitVec 8) → β)
    (block : α) (dst src : List (BitVec 8)) (overlap : Bool) (short : src.length < 16) :
    blockDecrypt backend block dst src overlap = (.error "crypto/aes: input not full block", false) :=
  blockEncrypt_shortInput backend block dst src overlap short

theorem blockDecrypt_dispatch
    (backend : α → List (BitVec 8) → List (BitVec 8) → β)
    (block : α) (dst src : List (BitVec 8)) (dstFits : 16 ≤ dst.length) (srcFits : 16 ≤ src.length) :
    blockDecrypt backend block dst src false = (.ok (backend block dst src), false) :=
  blockEncrypt_dispatch backend block dst src dstFits srcFits

end GoLean.Crypto.Internal.Fips140.Aes
