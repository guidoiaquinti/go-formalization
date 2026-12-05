import GoLean.Crypto.Cipher.NewGCMFallback

namespace GoLean.Crypto.Cipher

def gcmNonAESError :=
  "crypto/cipher: use of GCM with non-AES ciphers is not allowed in FIPS 140-only mode"

/-- Go 1.27.0 crypto/cipher/gcm.go:62–77. Dispatch on the concrete AES
type before checking FIPS-only policy. Backend results carry either an
error with a nil interface or a successful AEAD value. -/
def newGCMDispatch (fips isAES : Bool) (nonce tag : Int)
    (aes fallback : Int → Int → Except String α) : Except String α :=
  if isAES then aes nonce tag
  else if fips then .error gcmNonAESError
  else fallback nonce tag

theorem newGCMDispatch_aes (fips : Bool) (nonce tag : Int)
    (aes fallback : Int → Int → Except String α) :
    newGCMDispatch fips true nonce tag aes fallback = aes nonce tag := rfl

theorem newGCMDispatch_fips (nonce tag : Int) (aes fallback : Int → Int → Except String α) :
    newGCMDispatch true false nonce tag aes fallback = .error gcmNonAESError := rfl

end GoLean.Crypto.Cipher
