import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Internal.Fips140.Aes

/-- Go 1.27.0 crypto/internal/fips140/aes/aes.go:51–53 counts four
words per round key, with native signed integer wraparound. -/
def roundKeysSize (width : Nat) (rounds : Option Int) : Option Int :=
  rounds.map fun n => (((BitVec.ofInt width n) + 1) * 4).toInt

theorem roundKeysSize_standard :
    roundKeysSize 64 (some 10) = some 44 ∧
    roundKeysSize 64 (some 12) = some 52 ∧
    roundKeysSize 64 (some 14) = some 60 := by decide

theorem roundKeysSize_wrap :
    roundKeysSize 64 (some 9223372036854775807) = some 0 := by decide

end GoLean.Crypto.Internal.Fips140.Aes
