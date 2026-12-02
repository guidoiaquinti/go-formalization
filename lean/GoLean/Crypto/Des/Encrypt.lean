import GoLean.Crypto.Des.CryptBlock

namespace GoLean.Crypto.Des

private def desCipherCrypt (decrypt : Bool) (box : Nat → Nat → BitVec 32)
    (subkeys : List (BitVec 64)) (word : BitVec 64) (srcLen dstLen : Nat)
    (overlap : Bool) : Except String (BitVec 64) :=
  if srcLen < 8 then .error "crypto/des: input not full block"
  else if dstLen < 8 then .error "crypto/des: output not full block"
  else if overlap then .error "crypto/des: invalid buffer overlap"
  else .ok (cryptBlock box word subkeys decrypt)

/-- Go 1.27.0 crypto/des/cipher.go:47–58. Buffer geometry supplies the
overlap predicate for the first eight bytes of each slice. -/
def desCipherEncrypt := desCipherCrypt false

/-- Go 1.27.0 crypto/des/cipher.go:60–71 uses the same validation
before calling the block transform with decryption enabled. -/
def desCipherDecrypt := desCipherCrypt true

theorem desCipherEncrypt_shortSource (box : Nat → Nat → BitVec 32)
    (keys : List (BitVec 64)) (word : BitVec 64) (src dst : Nat) (overlap : Bool)
    (short : src < 8) :
    desCipherEncrypt box keys word src dst overlap = .error "crypto/des: input not full block" := by
  simp [desCipherEncrypt, desCipherCrypt, short]

theorem desCipherEncrypt_exactBlock (box : Nat → Nat → BitVec 32)
    (keys : List (BitVec 64)) (word : BitVec 64) :
    desCipherEncrypt box keys word 8 8 false = .ok (cryptBlock box word keys false) := by
  rfl

theorem desCipherDecrypt_shortSource (box : Nat → Nat → BitVec 32)
    (keys : List (BitVec 64)) (word : BitVec 64) (src dst : Nat) (overlap : Bool)
    (short : src < 8) :
    desCipherDecrypt box keys word src dst overlap = .error "crypto/des: input not full block" := by
  simp [desCipherDecrypt, desCipherCrypt, short]

theorem desCipherDecrypt_exactBlock (box : Nat → Nat → BitVec 32)
    (keys : List (BitVec 64)) (word : BitVec 64) :
    desCipherDecrypt box keys word 8 8 false = .ok (cryptBlock box word keys true) := rfl

end GoLean.Crypto.Des
