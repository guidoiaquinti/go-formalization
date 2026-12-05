import Init.Data.BitVec.Lemmas
import Init.Data.Int.DivMod.Lemmas

namespace GoLean.Encoding.Hex

/-- Go 1.27.0, src/encoding/hex/hex.go:39. Signed multiplication wraps at
the width of a Go int. -/
def encodedLen (width : Nat) (n : Int) : Int :=
  (BitVec.ofInt width (n * 2)).toInt

theorem encodedLen_noOverflow (width : Nat) (n : Int) (positive : 0 < width)
    (lower : -2 ^ (width - 1) ≤ n * 2) (upper : n * 2 < 2 ^ (width - 1)) :
    encodedLen width n = n * 2 :=
  BitVec.toInt_ofInt_eq_self positive lower upper

theorem encodedLen_wraps (width : Nat) (n : Int) :
    encodedLen width n = (n * 2).bmod (2 ^ width) :=
  BitVec.toInt_ofInt _

/-- Go 1.27.0, src/encoding/hex/hex.go:78. Go truncates a signed quotient
toward zero. -/
def decodedLen (n : Int) : Int := n.tdiv 2

theorem decodedLen_floorAdjusted (n : Int) :
    decodedLen n = n / 2 + if n < 0 ∧ n % 2 ≠ 0 then 1 else 0 := by
  rw [decodedLen, Int.tdiv_eq_ediv]
  simp only [Int.dvd_iff_emod_eq_zero, show Int.sign 2 = 1 by decide]
  split <;> split <;> omega

end GoLean.Encoding.Hex
