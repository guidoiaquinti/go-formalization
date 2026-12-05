import GoLean.Crypto.Internal.Fips140.Aes.Gcm.DeriveCounterGeneric

namespace GoLean.Crypto.Cipher

open GoLean.Crypto.Internal.Fips140.Aes.Gcm

/-- Go 1.27.0 crypto/cipher/gcm.go:318–328. The standard path writes
the nonce and final byte while preserving counter bytes 12 through 14. -/
def deriveCounter (hashKey initial : BitVec 128) (nonce : List (BitVec 8)) : BitVec 128 :=
  let computed := deriveCounterGeneric hashKey nonce
  if nonce.length = 12 then computed ||| (initial &&& 0xffffff00)
  else computed

theorem deriveCounter_standard (hashKey initial : BitVec 128) (nonce : List (BitVec 8))
    (standard : nonce.length = 12) :
    deriveCounter hashKey initial nonce =
      deriveCounterGeneric hashKey nonce ||| (initial &&& 0xffffff00) := by
  simp [deriveCounter, standard]

theorem deriveCounter_nonstandard (hashKey initial : BitVec 128) (nonce : List (BitVec 8))
    (nonstandard : nonce.length ≠ 12) :
    deriveCounter hashKey initial nonce = deriveCounterGeneric hashKey nonce := by
  simp [deriveCounter, nonstandard]

end GoLean.Crypto.Cipher
