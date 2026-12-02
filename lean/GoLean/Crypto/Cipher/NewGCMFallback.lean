namespace GoLean.Crypto.Cipher

inductive GCMFallbackResult where
  | invalidTag
  | invalidNonce
  | custom (nonce tag : Int)
  | invalidBlock
  | initialized (nonce tag : Int)

/-- Go 1.27.0 crypto/cipher/gcm.go:203–217 validates the tag before the
nonce, then checks for a custom constructor before querying block size. -/
def newGCMFallback (nonce tag : Int) (custom : Bool) (blockSize : Int) : GCMFallbackResult :=
  if tag < 12 ∨ 16 < tag then .invalidTag
  else if nonce ≤ 0 then .invalidNonce
  else if custom then .custom nonce tag
  else if blockSize ≠ 16 then .invalidBlock
  else .initialized nonce tag

theorem newGCMFallback_tagFirst (nonce tag size : Int) (custom : Bool)
    (invalid : tag < 12 ∨ 16 < tag) :
    newGCMFallback nonce tag custom size = .invalidTag := by
  simp [newGCMFallback, invalid]

theorem newGCMFallback_custom (nonce tag size : Int)
    (validTag : ¬ (tag < 12 ∨ 16 < tag)) (validNonce : ¬ nonce ≤ 0) :
    newGCMFallback nonce tag true size = .custom nonce tag := by
  simp [newGCMFallback, validTag, validNonce]

end GoLean.Crypto.Cipher
