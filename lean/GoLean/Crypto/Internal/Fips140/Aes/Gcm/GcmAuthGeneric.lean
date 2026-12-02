import GoLean.Crypto.Internal.Fips140.Aes.Gcm.Ghash

namespace GoLean.Crypto.Internal.Fips140.Aes.Gcm

private def bigEndian (size : Nat) (word : BitVec 128) : List (BitVec 8) :=
  (List.range size).map fun i => (word >>> (8 * (size - i - 1))).truncate 8

private def lengthBlock (aad ciphertext : List (BitVec 8)) : List (BitVec 8) :=
  let encoded := fun (n : Nat) => (BitVec.ofNat 64 (n * 8)).zeroExtend 128
  bigEndian 8 (encoded aad.length) ++ bigEndian 8 (encoded ciphertext.length)

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/gcm_generic.go:97–105.
Models the generic path with nonnil key and mask and a disjoint destination.
A short destination panics; a longer destination keeps its suffix. -/
def gcmAuthGeneric (out : List (BitVec 8)) (key mask : BitVec 128)
    (ciphertext aad : List (BitVec 8)) : Option (List (BitVec 8)) :=
  if out.length < 16 then none
  else
    let hash := ghash key false [aad, ciphertext, lengthBlock aad ciphertext]
    some (bigEndian 16 (hash ^^^ mask) ++ out.drop 16)

theorem gcmAuthGeneric_short (out : List (BitVec 8)) (key mask : BitVec 128)
    (ciphertext aad : List (BitVec 8)) (short : out.length < 16) :
    gcmAuthGeneric out key mask ciphertext aad = none := by
  simp [gcmAuthGeneric, short]

theorem gcmAuthGeneric_suffix (out : List (BitVec 8)) (key mask : BitVec 128)
    (ciphertext aad : List (BitVec 8)) (fits : ¬ out.length < 16) :
    (gcmAuthGeneric out key mask ciphertext aad).map (List.drop 16) = some (out.drop 16) := by
  simp [gcmAuthGeneric, fits, bigEndian]

end GoLean.Crypto.Internal.Fips140.Aes.Gcm
