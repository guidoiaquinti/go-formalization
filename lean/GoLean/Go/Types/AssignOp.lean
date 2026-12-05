import Init.Omega

namespace GoLean.Go.Types.AssignOp

/-- Go 1.27.0, go/types/stmt.go:165–171. The compound assignment
tokens and corresponding binary operators are parallel contiguous
ranges in go/token/token.go. -/
def assignOp (op : Int) : Int :=
  if 23 ≤ op ∧ op ≤ 33 then op + (12 - 23) else 0

private def declaredOperator : Int → Int
  | 23 => 12 -- +=
  | 24 => 13 -- -=
  | 25 => 14 -- *=
  | 26 => 15 -- /=
  | 27 => 16 -- %=
  | 28 => 17 -- &=
  | 29 => 18 -- |=
  | 30 => 19 -- ^=
  | 31 => 20 -- <<=
  | 32 => 21 -- >>=
  | 33 => 22 -- &^=
  | _ => 0 -- ILLEGAL

/-- The arithmetic encoding gives the exact declared operator for every
compound assignment and the illegal token for every other input. -/
theorem assignOp_spec (op : Int) : assignOp op = declaredOperator op := by
  unfold declaredOperator
  split <;> simp_all [assignOp]
  have outside : ¬ (23 ≤ op ∧ op ≤ 33) := by omega
  omega

end GoLean.Go.Types.AssignOp
