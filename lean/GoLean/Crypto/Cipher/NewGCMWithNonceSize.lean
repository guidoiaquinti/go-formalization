import GoLean.Crypto.Cipher.NewGCM

namespace GoLean.Crypto.Cipher

/-- Go 1.27.0 crypto/cipher/gcm.go:40–45,60–75,203–217 and
crypto/internal/fips140/aes/gcm/gcm.go:30–45. A missing result denotes
a nonpositive nonce rejected by either backend before block callbacks. -/
def newGCMWithNonceSize (fips aes custom : Bool) (blockSize nonce : Int) :
    Option (GCMRoute × Option (Nat × Nat)) :=
  if fips then some (.prohibited, none)
  else if nonce ≤ 0 then none
  else some ((newGCM false aes custom blockSize).1, some (nonce.toNat, 16))

theorem newGCMWithNonceSize_fips (aes custom : Bool) (size nonce : Int) :
    newGCMWithNonceSize true aes custom size nonce = some (.prohibited, none) := rfl

theorem newGCMWithNonceSize_invalid (aes custom : Bool) (size nonce : Int)
    (invalid : nonce ≤ 0) : newGCMWithNonceSize false aes custom size nonce = none := by
  simp [newGCMWithNonceSize, invalid]

end GoLean.Crypto.Cipher
