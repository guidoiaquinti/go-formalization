import GoLean.Crypto.Aes.KeySizeError

namespace GoLean.Crypto.Internal.Fips140.Aes

/-- Go 1.27.0 crypto/internal/fips140/aes/aes.go:57–59 uses the same
prefix and native decimal formatting as the public AES error. -/
def keySizeError := GoLean.Crypto.Aes.keySizeError

theorem keySizeError_minInt64 :
    keySizeError 64 (-9223372036854775808) =
      "crypto/aes: invalid key size -9223372036854775808" :=
  GoLean.Crypto.Aes.keySizeError_minInt64

theorem keySizeError_negative : keySizeError 32 (-3) = "crypto/aes: invalid key size -3" :=
  GoLean.Crypto.Aes.keySizeError_negative

end GoLean.Crypto.Internal.Fips140.Aes
