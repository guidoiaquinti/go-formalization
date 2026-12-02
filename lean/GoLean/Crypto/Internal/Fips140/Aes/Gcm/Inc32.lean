import GoLean.Crypto.Cipher.GcmInc32

namespace GoLean.Crypto.Internal.Fips140.Aes.Gcm

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/gcm_generic.go:90–93
uses the same final-word increment as crypto/cipher. -/
def gcmInc32 := GoLean.Crypto.Cipher.gcmInc32

theorem gcmInc32_wrap :
    gcmInc32 (List.replicate 12 0xa5 ++ List.replicate 4 0xff) =
      List.replicate 12 0xa5 ++ List.replicate 4 0 :=
  GoLean.Crypto.Cipher.gcmInc32_wrap

end GoLean.Crypto.Internal.Fips140.Aes.Gcm
