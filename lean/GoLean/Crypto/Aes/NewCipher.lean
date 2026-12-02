import GoLean.Crypto.Aes.KeySizeError

namespace GoLean.Crypto.Aes

inductive CipherResult where
  | invalidSize (size : Nat)
  | initialized (key : List (BitVec 8)) (blockSize : Nat)
  deriving DecidableEq

/-- Go 1.27.0 crypto/aes/aes.go:36–48. Checks key length before delegation.
An initialized standard backend is represented by its key and block size. -/
def newCipher (key : List (BitVec 8)) : CipherResult :=
  match key.length with
  | 16 | 24 | 32 => .initialized key 16
  | n => .invalidSize n

theorem newCipher_accepted (key : List (BitVec 8))
    (valid : key.length = 16 ∨ key.length = 24 ∨ key.length = 32) :
    newCipher key = .initialized key 16 := by
  rcases valid with h | h | h <;> simp [newCipher, h]

theorem newCipher_rejectsEmpty : newCipher [] = .invalidSize 0 := rfl

end GoLean.Crypto.Aes
