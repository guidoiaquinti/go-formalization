import GoLean.Crypto.Cipher.CbcEncrypterSetIV

namespace GoLean.Crypto.Internal.Fips140.Aes

/-- Go 1.27.0 crypto/internal/fips140/aes/cbc.go:43–48. The stored IV
is a fixed 16-byte array, represented by a vector. -/
def cbcEncrypterSetIV (current : Vector (BitVec 8) 16) (input : List (BitVec 8)) :=
  GoLean.Crypto.Cipher.cbcEncrypterSetIV current.toList input

theorem cbcEncrypterSetIV_copies (current : Vector (BitVec 8) 16) (input : List (BitVec 8))
    (fits : input.length = 16) : cbcEncrypterSetIV current input = (false, input) := by
  simp [cbcEncrypterSetIV, GoLean.Crypto.Cipher.cbcEncrypterSetIV, fits]

theorem cbcEncrypterSetIV_rejects (current : Vector (BitVec 8) 16) (input : List (BitVec 8))
    (mismatch : input.length ≠ 16) :
    cbcEncrypterSetIV current input = (true, current.toList) := by
  simp [cbcEncrypterSetIV, GoLean.Crypto.Cipher.cbcEncrypterSetIV, mismatch]

/-- Go 1.27.0 crypto/internal/fips140/aes/cbc.go:97–102 makes the same
fixed-width IV check and copy on a decrypter. -/
def cbcDecrypterSetIV := cbcEncrypterSetIV

theorem cbcDecrypterSetIV_copies (current : Vector (BitVec 8) 16) (input : List (BitVec 8))
    (fits : input.length = 16) : cbcDecrypterSetIV current input = (false, input) :=
  cbcEncrypterSetIV_copies current input fits

theorem cbcDecrypterSetIV_rejects (current : Vector (BitVec 8) 16) (input : List (BitVec 8))
    (mismatch : input.length ≠ 16) :
    cbcDecrypterSetIV current input = (true, current.toList) :=
  cbcEncrypterSetIV_rejects current input mismatch

end GoLean.Crypto.Internal.Fips140.Aes
