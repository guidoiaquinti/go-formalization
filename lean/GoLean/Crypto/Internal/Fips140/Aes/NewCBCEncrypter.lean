import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Internal.Fips140.Aes

/-- Go 1.27.0 crypto/internal/fips140/aes/cbc.go:20–22. The expanded
block is a value supplied by the caller. A nil block panics at dereference. -/
def newCBCEncrypter (block : Option α) (iv : Vector (BitVec 8) 16) :
    Option (α × Vector (BitVec 8) 16) :=
  block.map fun state => (state, iv)

theorem newCBCEncrypter_snapshot (block : α) (iv : Vector (BitVec 8) 16) :
    newCBCEncrypter (some block) iv = some (block, iv) := rfl

theorem newCBCEncrypter_nil (iv : Vector (BitVec 8) 16) :
    newCBCEncrypter (α := Nat) none iv = none := rfl

/-- Go 1.27.0 crypto/internal/fips140/aes/cbc.go:74–76 copies the block
and IV into the decrypter in the same way. -/
def newCBCDecrypter := @newCBCEncrypter

theorem newCBCDecrypter_snapshot (block : α) (iv : Vector (BitVec 8) 16) :
    newCBCDecrypter (some block) iv = some (block, iv) := rfl

theorem newCBCDecrypter_nil (iv : Vector (BitVec 8) 16) :
    newCBCDecrypter (α := Nat) none iv = none := rfl

end GoLean.Crypto.Internal.Fips140.Aes
