import GoLean.Crypto.Cipher.NewCBCEncrypter

namespace GoLean.Crypto.Cipher

/-- Go 1.27.0 crypto/cipher/cbc.go:129–143. Decryption uses the same
dispatch order with a decrypter-specific hook and return type. -/
def newCBCDecrypter := newCBCEncrypter

theorem newCBCDecrypter_checksIV (length : Nat) (size : Int) (aes fips custom : Bool)
    (bad : (length : Int) ≠ size) :
    newCBCDecrypter length size aes fips custom = .invalidIV :=
  newCBCEncrypter_checksIV length size aes fips custom bad

theorem newCBCDecrypter_fipsPrecedesCustom (length : Nat) :
    newCBCDecrypter length length false true true = .prohibited :=
  newCBCEncrypter_fipsPrecedesCustom length

end GoLean.Crypto.Cipher
