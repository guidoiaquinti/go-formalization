namespace GoLean.Crypto.Cipher

inductive RandomNonceOpenError where
  | panic (message : String)
  | authentication
  deriving DecidableEq

/-- Go 1.27.0 crypto/cipher/gcm.go:160–193. Overlap flags apply after
allocation. Exact aliasing preserves the extracted nonce and moves the
ciphertext; both routes hand the same bytes to the backend. -/
def randomNonceOpen (nonceLength : Nat) (inexact aadOverlap : Bool)
    (dst framed aad : List (BitVec 8))
    (backend : List (BitVec 8) → List (BitVec 8) → List (BitVec 8) → Option (List (BitVec 8))) :
    Except RandomNonceOpenError (List (BitVec 8)) :=
  if nonceLength != 0 then .error (.panic "crypto/cipher: non-empty nonce passed to GCMWithRandomNonce")
  else if framed.length < 28 then .error .authentication
  else if inexact then .error (.panic "crypto/cipher: invalid buffer overlap of output and input")
  else if aadOverlap then .error (.panic "crypto/cipher: invalid buffer overlap of output and additional data")
  else match backend (framed.take 12) (framed.drop 12) aad with
    | none => .error .authentication
    | some plaintext => .ok (dst ++ plaintext)

theorem randomNonceOpen_short (inexact aadOverlap : Bool) (dst framed aad : List (BitVec 8))
    (backend : List (BitVec 8) → List (BitVec 8) → List (BitVec 8) → Option (List (BitVec 8)))
    (short : framed.length < 28) :
    randomNonceOpen 0 inexact aadOverlap dst framed aad backend = .error .authentication := by
  simp [randomNonceOpen, short]

end GoLean.Crypto.Cipher
