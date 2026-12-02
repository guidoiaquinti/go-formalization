import GoLean.Crypto.Aes.NewCipher

namespace GoLean.Crypto.Internal.Fips140.Aes

/-- Go 1.27.0 crypto/internal/fips140/aes/aes.go:64–80 validates
the key length before expanding it. The initialized block is
represented by the supplied key and its block size. -/
def newBlockCipher := GoLean.Crypto.Aes.newCipher

theorem newBlockCipher_accepted (key : List (BitVec 8))
    (valid : key.length = 16 ∨ key.length = 24 ∨ key.length = 32) :
    newBlockCipher key = .initialized key 16 :=
  GoLean.Crypto.Aes.newCipher_accepted key valid

theorem newBlockCipher_rejectsEmpty : newBlockCipher [] = .invalidSize 0 := rfl

end GoLean.Crypto.Internal.Fips140.Aes
