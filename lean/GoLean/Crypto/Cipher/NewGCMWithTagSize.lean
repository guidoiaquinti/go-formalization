import GoLean.Crypto.Cipher.NewGCM

namespace GoLean.Crypto.Cipher

/-- Go 1.27.0 crypto/cipher/gcm.go:55–60,203–217 and
crypto/internal/fips140/aes/gcm/gcm.go:30–45. A missing result denotes
a tag size rejected before consulting the supplied block. -/
def newGCMWithTagSize (fips aes custom : Bool) (blockSize tag : Int) :
    Option (GCMRoute × Option (Nat × Nat)) :=
  if fips then some (.prohibited, none)
  else if tag < 12 ∨ 16 < tag then none
  else some ((newGCM false aes custom blockSize).1, some (12, tag.toNat))

theorem newGCMWithTagSize_fips (aes custom : Bool) (size tag : Int) :
    newGCMWithTagSize true aes custom size tag = some (.prohibited, none) := rfl

theorem newGCMWithTagSize_invalid (aes custom : Bool) (size tag : Int)
    (invalid : tag < 12 ∨ 16 < tag) :
    newGCMWithTagSize false aes custom size tag = none := by
  simp [newGCMWithTagSize, invalid]

end GoLean.Crypto.Cipher
