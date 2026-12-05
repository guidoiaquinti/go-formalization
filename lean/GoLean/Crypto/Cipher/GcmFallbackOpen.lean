import GoLean.Crypto.Cipher.GcmFallbackSeal

namespace GoLean.Crypto.Cipher

inductive FallbackOpenResult where
  | panic (message : String)
  | rejected (cleared : List (BitVec 8))
  | opened (output : List (BitVec 8))

/-- Go 1.27.0 crypto/cipher/gcm.go:271–314. The rejected result carries
the bytes written to the appended destination region on failure. -/
def gcmFallbackOpen (encrypt : List (BitVec 8) → List (BitVec 8))
    (nonceSize tagSize : Nat) (inexact aadOverlap : Bool)
    (dst nonce framed aad : List (BitVec 8)) : FallbackOpenResult :=
  if nonce.length != nonceSize then .panic "crypto/cipher: incorrect nonce length given to GCM"
  else if tagSize < 12 then .panic "crypto/cipher: incorrect GCM tag size"
  else if framed.length < tagSize || framed.length > (2^32-2)*16 + tagSize then .rejected []
  else if inexact then .panic "crypto/cipher: invalid buffer overlap of output and input"
  else if aadOverlap then .panic "crypto/cipher: invalid buffer overlap of output and additional data"
  else if tagSize > 16 then .panic s!"runtime error: slice bounds out of range [:{tagSize}] with length 16"
  else
    let payloadSize := framed.length - tagSize
    let ciphertext := framed.take payloadSize
    let (key, mask, counter) := fallbackGCMSetup encrypt nonce
    let tag := (gcmAuth (List.replicate 16 0) key mask ciphertext aad).2.getD []
    let region := List.replicate payloadSize 0
    if tag.take tagSize != framed.drop payloadSize then .rejected region
    else .opened (dst ++ (gcmCounterCryptGeneric encrypt region ciphertext counter).output)

theorem gcmFallbackOpen_short (encrypt : List (BitVec 8) → List (BitVec 8))
    (nonceSize tagSize : Nat) (inexact aadOverlap : Bool)
    (dst nonce framed aad : List (BitVec 8))
    (nonceOK : nonce.length = nonceSize) (tagOK : 12 ≤ tagSize)
    (short : framed.length < tagSize) :
    gcmFallbackOpen encrypt nonceSize tagSize inexact aadOverlap dst nonce framed aad =
      .rejected [] := by
  simp [gcmFallbackOpen, nonceOK, Nat.not_lt_of_ge tagOK, short]

end GoLean.Crypto.Cipher
