import GoLean.Crypto.Cipher.DeriveCounter
import GoLean.Crypto.Cipher.GcmAuth
import GoLean.Crypto.Cipher.GcmCounterCryptGeneric

namespace GoLean.Crypto.Cipher

private def pack (bytes : List (BitVec 8)) : BitVec 128 :=
  bytes.foldl (fun w b => (w <<< 8) ||| b.zeroExtend 128) 0

private def unpack (w : BitVec 128) : List (BitVec 8) :=
  (List.range 16).map (fun i => (w >>> (8 * (15-i))).truncate 8)

/-- The fallback derives its hash key, consumes the initial counter for
the tag mask, and starts the payload at the following counter. -/
def fallbackGCMSetup (encrypt : List (BitVec 8) → List (BitVec 8))
    (nonce : List (BitVec 8)) : BitVec 128 × BitVec 128 × List (BitVec 8) :=
  let zero := List.replicate 16 0
  let key := pack (encrypt zero)
  let counter := unpack (deriveCounter key 0 nonce)
  let mask := gcmCounterCryptGeneric encrypt zero zero counter
  (key, pack mask.output, mask.counter)

/-- Go 1.27.0 crypto/cipher/gcm.go:236–267, with a pure full-block cipher.
The overlap predicates describe the appended region after allocation. -/
def gcmFallbackSeal (encrypt : List (BitVec 8) → List (BitVec 8))
    (nonceSize tagSize : Nat) (inexact aadOverlap : Bool)
    (dst nonce plaintext aad : List (BitVec 8)) : Except String (List (BitVec 8)) :=
  if nonce.length != nonceSize then .error "crypto/cipher: incorrect nonce length given to GCM"
  else if nonceSize == 0 then .error "crypto/cipher: incorrect GCM nonce size"
  else if plaintext.length > (2^32-2)*16 then .error "crypto/cipher: message too large for GCM"
  else if inexact then .error "crypto/cipher: invalid buffer overlap of output and input"
  else if aadOverlap then .error "crypto/cipher: invalid buffer overlap of output and additional data"
  else
    let (key, mask, counter) := fallbackGCMSetup encrypt nonce
    let padded := List.replicate plaintext.length 0
    let ciphertext := (gcmCounterCryptGeneric encrypt padded plaintext counter).output
    let tag := (gcmAuth (List.replicate 16 0) key mask ciphertext aad).2.getD []
    .ok (dst ++ ciphertext ++ tag.take tagSize)

theorem gcmFallbackSeal_nonceFirst (encrypt : List (BitVec 8) → List (BitVec 8))
    (nonceSize tagSize : Nat) (inexact aadOverlap : Bool)
    (dst nonce plaintext aad : List (BitVec 8)) (wrong : nonce.length ≠ nonceSize) :
    gcmFallbackSeal encrypt nonceSize tagSize inexact aadOverlap dst nonce plaintext aad =
      .error "crypto/cipher: incorrect nonce length given to GCM" := by
  simp [gcmFallbackSeal, wrong]

end GoLean.Crypto.Cipher
