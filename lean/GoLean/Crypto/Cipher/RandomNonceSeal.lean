namespace GoLean.Crypto.Cipher

/-- Go 1.27.0 crypto/cipher/gcm.go:113–158. Overlap predicates refer
to the appended region after any allocation. The delegate receives the
plaintext contents and whether they were moved into the ciphertext region. -/
def randomNonceSeal (nonceLength : Nat) (inexactPlain aadOverlap exactPlain : Bool)
    (dst plaintext aad : List (BitVec 8))
    (backend : Bool → List (BitVec 8) → List (BitVec 8) → List (BitVec 8) × List (BitVec 8)) :
    Except String (List (BitVec 8)) :=
  if nonceLength != 0 then .error "crypto/cipher: non-empty nonce passed to GCMWithRandomNonce"
  else if inexactPlain then .error "crypto/cipher: invalid buffer overlap of output and input"
  else if aadOverlap then .error "crypto/cipher: invalid buffer overlap of output and additional data"
  else
    let (nonce, ciphertextAndTag) := backend exactPlain plaintext aad
    .ok (dst ++ nonce ++ ciphertextAndTag)

theorem randomNonceSeal_framing (inPlace : Bool) (dst plaintext aad : List (BitVec 8))
    (backend : Bool → List (BitVec 8) → List (BitVec 8) → List (BitVec 8) × List (BitVec 8)) :
    randomNonceSeal 0 false false inPlace dst plaintext aad backend =
      .ok (dst ++ (backend inPlace plaintext aad).1 ++ (backend inPlace plaintext aad).2) := rfl

end GoLean.Crypto.Cipher
