import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Internal.Fips140.Aes

/-- Go 1.27.0 crypto/internal/fips140/aes/aes.go:129–131.
The backend models the delegated operation, including its destination write. -/
def encryptBlockInternal
    (backend : α → List (BitVec 8) → List (BitVec 8) → β)
    (block : α) (dst src : List (BitVec 8)) (approved : Bool) : β × Bool :=
  (backend block dst src, approved)

theorem encryptBlockInternal_forward
    (backend : α → List (BitVec 8) → List (BitVec 8) → β)
    (block : α) (dst src : List (BitVec 8)) (approved : Bool) :
    encryptBlockInternal backend block dst src approved = (backend block dst src, approved) := rfl

end GoLean.Crypto.Internal.Fips140.Aes
