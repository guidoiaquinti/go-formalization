namespace GoLean.Crypto.Cipher

inductive CTRRoute where
  | aes
  | aesInvalid
  | prohibited
  | custom
  | invalidIV
  | generic
  deriving DecidableEq

/-- Go 1.27.0 crypto/cipher/ctr.go:41–65 and internal/fips140/aes/ctr.go:31–41.
Selects the AES, custom or generic constructor and records IV rejection. -/
def newCTR (length : Nat) (size : Int) (aes fips custom : Bool) : CTRRoute :=
  if aes then if length = 16 then .aes else .aesInvalid
  else if fips then .prohibited
  else if custom then .custom
  else if (length : Int) ≠ size then .invalidIV
  else .generic

theorem newCTR_aesFirst (fips custom : Bool) (size : Int) :
    newCTR 16 size true fips custom = .aes := rfl

theorem newCTR_customBeforeIV (length : Nat) (size : Int) :
    newCTR length size false false true = .custom := rfl

end GoLean.Crypto.Cipher
