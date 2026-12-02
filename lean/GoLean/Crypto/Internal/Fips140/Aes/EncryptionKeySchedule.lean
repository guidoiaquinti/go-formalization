import GoLean.Crypto.Internal.Fips140.Aes.RoundKeysSize

namespace GoLean.Crypto.Internal.Fips140.Aes

/-- Go 1.27.0 crypto/internal/fips140/aes/aes_asm.go:78–80. Models the
contents of the schedule view, with none representing a nil or bounds panic. -/
def encryptionKeySchedule (width : Nat) (rounds : Option Int) (words : List (BitVec 32)) :
    Option (List (BitVec 32)) := do
  let size ← roundKeysSize width rounds
  if size < 0 ∨ (words.length : Int) < size then none
  else some (words.take size.toNat)

theorem encryptionKeySchedule_aes128 (words : List (BitVec 32))
    (fits : 44 ≤ words.length) :
    encryptionKeySchedule 64 (some 10) words = some (words.take 44) := by
  have size := roundKeysSize_standard.1
  have within : ¬ (words.length : Int) < 44 := by omega
  simp [encryptionKeySchedule, size, within]

theorem encryptionKeySchedule_nil (width : Nat) (words : List (BitVec 32)) :
    encryptionKeySchedule width none words = none := rfl

end GoLean.Crypto.Internal.Fips140.Aes
