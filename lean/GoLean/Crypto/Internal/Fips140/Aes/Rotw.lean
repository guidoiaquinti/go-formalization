import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Internal.Fips140.Aes

/-- Go 1.27.0 crypto/internal/fips140/aes/aes_generic.go:144. -/
def rotw (word : BitVec 32) : BitVec 32 :=
  (word <<< 8) ||| (word >>> 24)

theorem rotw_rotateLeft (word : BitVec 32) :
    rotw word = word.rotateLeft 8 := rfl

end GoLean.Crypto.Internal.Fips140.Aes
