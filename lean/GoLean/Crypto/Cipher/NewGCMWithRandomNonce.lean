import GoLean.Crypto.Cipher.RandomNonceOverhead

namespace GoLean.Crypto.Cipher

inductive RandomNonceBlock where
  | nonAES | nilAES | aes

inductive RandomNonceInit where
  | rejected
  | nilPanic
  | wrapper (nonceSize overhead : Nat)

/-- Go 1.27.0 crypto/cipher/gcm.go:89–111. The constructor requires the
concrete AES block. The successful wrapper hides the generated nonce
from the caller and includes its width in the overhead. -/
def newGCMWithRandomNonce : RandomNonceBlock → RandomNonceInit
  | .nonAES => .rejected
  | .nilAES => .nilPanic
  | .aes => .wrapper randomNonceSize randomNonceOverhead

theorem newGCMWithRandomNonce_sizes :
    newGCMWithRandomNonce .aes = .wrapper 0 28 := rfl

theorem newGCMWithRandomNonce_rejects :
    newGCMWithRandomNonce .nonAES = .rejected := rfl

end GoLean.Crypto.Cipher
