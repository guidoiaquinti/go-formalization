import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Des

inductive NewCipherResult where
  | prohibited
  | invalidSize (size : Nat)
  | initialized (key : List (BitVec 8))
  deriving DecidableEq

/-- Go 1.27.0 crypto/des/cipher.go:31–43. An initialized cipher is
represented by the key passed to subkey generation. -/
def newCipher (enforced : Bool) (key : List (BitVec 8)) : NewCipherResult :=
  if enforced then .prohibited
  else if key.length ≠ 8 then .invalidSize key.length
  else .initialized key

theorem newCipher_enforcement_first (key : List (BitVec 8)) :
    newCipher true key = .prohibited := rfl

theorem newCipher_accepts_eight (key : List (BitVec 8)) (len : key.length = 8) :
    newCipher false key = .initialized key := by
  simp [newCipher, len]

theorem newCipher_rejects_other_sizes (key : List (BitVec 8)) (len : key.length ≠ 8) :
    newCipher false key = .invalidSize key.length := by
  simp [newCipher, len]

inductive NewTripleCipherResult where
  | prohibited
  | invalidSize (size : Nat)
  | initialized (first second third : List (BitVec 8))
  deriving DecidableEq

/-- Go 1.27.0 crypto/des/cipher.go:79–93. A successful result records
the arguments of the three subkey-generation calls, in order. -/
def newTripleDESCipher (enforced : Bool) (key : List (BitVec 8)) : NewTripleCipherResult :=
  if enforced then .prohibited
  else if key.length ≠ 24 then .invalidSize key.length
  else .initialized (key.take 8) ((key.drop 8).take 8) (key.drop 16)

theorem newTripleDESCipher_enforcement_first (key : List (BitVec 8)) :
    newTripleDESCipher true key = .prohibited := rfl

theorem newTripleDESCipher_splits (key : List (BitVec 8)) (len : key.length = 24) :
    newTripleDESCipher false key =
      .initialized (key.take 8) ((key.drop 8).take 8) (key.drop 16) := by
  simp [newTripleDESCipher, len]

theorem newTripleDESCipher_rejects_other_sizes (key : List (BitVec 8))
    (len : key.length ≠ 24) :
    newTripleDESCipher false key = .invalidSize key.length := by
  simp [newTripleDESCipher, len]

end GoLean.Crypto.Des
