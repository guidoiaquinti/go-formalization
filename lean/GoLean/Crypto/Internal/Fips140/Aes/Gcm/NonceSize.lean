import GoLean.Crypto.Cipher.GcmFallbackNonceSize

namespace GoLean.Crypto.Internal.Fips140.Aes.Gcm

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/gcm.go:55–57 returns
the stored nonce size. A nil receiver panics at the field access. -/
def gcmNonceSize := GoLean.Crypto.Cipher.gcmFallbackNonceSize

theorem gcmNonceSize_stored (size : Int) :
    gcmNonceSize (some size) = .ok size := rfl

theorem gcmNonceSize_nil : gcmNonceSize none = .error () := rfl

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/gcm.go:59–61 returns the tag size. -/
def gcmOverhead := GoLean.Crypto.Cipher.gcmFallbackOverhead

theorem gcmOverhead_stored (size : Int) :
    gcmOverhead (some size) = .ok size := rfl

theorem gcmOverhead_nil : gcmOverhead none = .error () := rfl

end GoLean.Crypto.Internal.Fips140.Aes.Gcm
