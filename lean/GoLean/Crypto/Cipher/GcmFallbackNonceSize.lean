import GoLean.Crypto.Cipher.CbcEncrypterBlockSize

namespace GoLean.Crypto.Cipher

/-- Go 1.27.0 crypto/cipher/gcm.go:228–230 reads the stored nonce size.
A nil receiver panics when the field is read. -/
def gcmFallbackNonceSize := cbcEncrypterBlockSize

theorem gcmFallbackNonceSize_stored (size : Int) :
    gcmFallbackNonceSize (some size) = .ok size := rfl

theorem gcmFallbackNonceSize_nil : gcmFallbackNonceSize none = .error () := rfl

/-- Go 1.27.0 crypto/cipher/gcm.go:232–234 reads the stored tag size. -/
def gcmFallbackOverhead := gcmFallbackNonceSize

theorem gcmFallbackOverhead_stored (size : Int) :
    gcmFallbackOverhead (some size) = .ok size := rfl

theorem gcmFallbackOverhead_nil : gcmFallbackOverhead none = .error () := rfl

end GoLean.Crypto.Cipher
