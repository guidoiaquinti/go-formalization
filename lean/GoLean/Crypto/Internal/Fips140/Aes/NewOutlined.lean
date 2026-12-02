import GoLean.Crypto.Internal.Fips140.Aes.New

namespace GoLean.Crypto.Internal.Fips140.Aes

/-- Go 1.27.0 crypto/internal/fips140/aes/aes.go:73–80 validates
before passing the supplied block storage to newBlock. The token
represents the identity of the nonnil storage. -/
def newOutlined (storage : Nat) (key : List (BitVec 8)) :
    Except Nat (Nat × List (BitVec 8) × Nat) :=
  match newBlockCipher key with
  | .invalidSize size => .error size
  | .initialized bytes size => .ok (storage, bytes, size)

theorem newOutlined_reuses (storage : Nat) (key : List (BitVec 8))
    (valid : key.length = 16 ∨ key.length = 24 ∨ key.length = 32) :
    newOutlined storage key = .ok (storage, key, 16) := by
  simp [newOutlined, newBlockCipher_accepted key valid]

theorem newOutlined_rejectsEmpty (storage : Nat) :
    newOutlined storage [] = .error 0 := rfl

end GoLean.Crypto.Internal.Fips140.Aes
