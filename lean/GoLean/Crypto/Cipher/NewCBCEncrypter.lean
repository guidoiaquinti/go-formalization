namespace GoLean.Crypto.Cipher

inductive CBCEncrypterRoute where
  | invalidIV | aes | prohibited | custom | generic
  deriving DecidableEq

/-- Go 1.27.0 crypto/cipher/cbc.go:50–64. The first size is the observed
BlockSize result. Successful variants identify the delegated constructor. -/
def newCBCEncrypter (ivLength : Nat) (firstSize : Int) (aes fips custom : Bool) :
    CBCEncrypterRoute :=
  if ivLength ≠ firstSize then .invalidIV
  else if aes then .aes
  else if fips then .prohibited
  else if custom then .custom
  else .generic

theorem newCBCEncrypter_checksIV (length : Nat) (size : Int) (aes fips custom : Bool)
    (bad : (length : Int) ≠ size) :
    newCBCEncrypter length size aes fips custom = .invalidIV := by
  simp [newCBCEncrypter, bad]

theorem newCBCEncrypter_fipsPrecedesCustom (length : Nat) :
    newCBCEncrypter length length false true true = .prohibited := by
  simp [newCBCEncrypter]

end GoLean.Crypto.Cipher
