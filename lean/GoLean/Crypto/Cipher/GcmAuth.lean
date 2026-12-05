import GoLean.Crypto.Internal.Fips140.Aes.Gcm.GcmAuthGeneric

namespace GoLean.Crypto.Cipher

open GoLean.Crypto.Internal.Fips140.Aes.Gcm

/-- Go 1.27.0 crypto/cipher/gcm.go:352–358 and
crypto/internal/fips140/aes/gcm/ghash.go. The exported GHASH records a
non-approved service before the XOR, including when a short destination panics.
The generic model supplies the shared length block, hash and XOR. -/
def gcmAuth (out : List (BitVec 8)) (key mask : BitVec 128)
    (ciphertext aad : List (BitVec 8)) : Bool × Option (List (BitVec 8)) :=
  (false, gcmAuthGeneric out key mask ciphertext aad)

theorem gcmAuth_short (out : List (BitVec 8)) (key mask : BitVec 128)
    (ciphertext aad : List (BitVec 8)) (short : out.length < 16) :
    gcmAuth out key mask ciphertext aad = (false, none) := by
  simp [gcmAuth, gcmAuthGeneric_short out key mask ciphertext aad short]

theorem gcmAuth_suffix (out : List (BitVec 8)) (key mask : BitVec 128)
    (ciphertext aad : List (BitVec 8)) (fits : ¬ out.length < 16) :
    ((gcmAuth out key mask ciphertext aad).2.map (List.drop 16)) = some (out.drop 16) :=
  gcmAuthGeneric_suffix out key mask ciphertext aad fits

end GoLean.Crypto.Cipher
