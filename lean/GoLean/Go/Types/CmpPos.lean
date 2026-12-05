import Init.Data.BitVec.Lemmas

namespace GoLean.Go.Types.CmpPos

/-- Go 1.27.0, go/types/util.go:28. Both token.Pos and the returned int
have native signed width. Subtraction is performed at that width. -/
def cmpPos {width : Nat} (p q : BitVec width) : Int :=
  (p - q).toInt

theorem cmpPos_wrapped {width : Nat} (p q : BitVec width) :
    cmpPos p q = (p.toInt - q.toInt).bmod (2 ^ width) :=
  BitVec.toInt_sub

/-- Nonnegative positions, including NoPos, have a difference within
the representable signed range. -/
theorem cmpPos_nonnegative {width : Nat} (positive : 0 < width) (p q : Int)
    (pLower : 0 ≤ p) (qLower : 0 ≤ q)
    (pUpper : p < 2 ^ (width - 1)) (qUpper : q < 2 ^ (width - 1)) :
    cmpPos (BitVec.ofInt width p) (BitVec.ofInt width q) = p - q := by
  rw [cmpPos_wrapped,
    BitVec.toInt_ofInt_eq_self positive (by omega : -2 ^ (width - 1) ≤ p) pUpper,
    BitVec.toInt_ofInt_eq_self positive (by omega : -2 ^ (width - 1) ≤ q) qUpper,
    ← BitVec.toInt_ofInt]
  exact BitVec.toInt_ofInt_eq_self positive (by omega) (by omega)

end GoLean.Go.Types.CmpPos
