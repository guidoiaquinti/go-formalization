import Init.Data.BitVec.Lemmas

namespace GoLean.Crypto.Ecdh

/-- Go 1.27.0 crypto/ecdh/x25519.go:144–150 and
crypto/internal/fips140/ecdh/ecdh.go:273–279 both accumulate the bitwise OR
of all bytes before comparing with zero. -/
def isZero (bytes : List (BitVec 8)) : Bool :=
  bytes.foldl (· ||| ·) 0#8 == 0#8

private theorem foldOr_zero (bytes : List (BitVec 8)) (acc : BitVec 8) :
    bytes.foldl (· ||| ·) acc = 0#8 ↔ acc = 0#8 ∧ ∀ b ∈ bytes, b = 0#8 := by
  induction bytes generalizing acc with
  | nil => simp
  | cons b rest ih =>
    rw [List.foldl_cons, ih, BitVec.or_eq_zero_iff, and_assoc]
    simp

theorem isZero_iff (bytes : List (BitVec 8)) :
    isZero bytes = true ↔ ∀ b ∈ bytes, b = 0#8 := by
  simp only [isZero, beq_iff_eq]
  rw [foldOr_zero]
  simp

end GoLean.Crypto.Ecdh
