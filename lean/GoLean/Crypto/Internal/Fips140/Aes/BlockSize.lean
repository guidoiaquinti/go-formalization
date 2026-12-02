namespace GoLean.Crypto.Internal.Fips140.Aes

/-- Go 1.27.0 crypto/internal/fips140/aes/aes.go:94 returns the AES block
size without accessing the receiver, including a nil receiver. -/
def blockSize (_ : Option Nat) : Nat := 16

theorem blockSize_bytes (receiver : Option Nat) : blockSize receiver = 16 := rfl

/-- Go 1.27.0 crypto/internal/fips140/aes/cbc.go:24 also ignores the receiver. -/
def cbcEncrypterBlockSize := blockSize

theorem cbcEncrypterBlockSize_bytes (receiver : Option Nat) :
    cbcEncrypterBlockSize receiver = 16 := rfl

/-- Go 1.27.0 crypto/internal/fips140/aes/cbc.go:78 ignores the receiver. -/
def cbcDecrypterBlockSize := blockSize

theorem cbcDecrypterBlockSize_bytes (receiver : Option Nat) :
    cbcDecrypterBlockSize receiver = 16 := rfl

end GoLean.Crypto.Internal.Fips140.Aes
