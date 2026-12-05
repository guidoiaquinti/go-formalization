import Init.Data.BitVec.Basic

namespace GoLean.Go.Build.Constraint

private def wrapOperand (bytes : List (BitVec 8)) (wrap : Bool) : List (BitVec 8) :=
  if wrap then 40 :: bytes ++ [41] else bytes

/-- Go 1.27.0 go/build/constraint/expr.go:93–103. Render the left
operand before the right; wrap disjunctions before joining. -/
def andString (left right : Option (List (BitVec 8) × Bool)) :
    Except Unit (List (BitVec 8)) :=
  match left with
  | none => .error ()
  | some (l, orLeft) =>
    match right with
    | none => .error ()
    | some (r, orRight) => .ok (wrapOperand l orLeft ++ [32, 38, 38, 32] ++ wrapOperand r orRight)

theorem andString_wrapBoth (l r : List (BitVec 8)) :
    andString (some (l, true)) (some (r, true)) =
      .ok ((40 :: l ++ [41]) ++ [32, 38, 38, 32] ++ (40 :: r ++ [41])) := rfl

theorem andString_plain (l r : List (BitVec 8)) :
    andString (some (l, false)) (some (r, false)) = .ok (l ++ [32, 38, 38, 32] ++ r) := rfl

/-- Go 1.27.0 go/build/constraint/expr.go:123–133. The flags identify
conjunction operands. A missing rendering represents an operand panic. -/
def orString (left right : Option (List (BitVec 8) × Bool)) :
    Except Unit (List (BitVec 8)) :=
  match left with
  | none => .error ()
  | some (l, andLeft) =>
    match right with
    | none => .error ()
    | some (r, andRight) => .ok (wrapOperand l andLeft ++ [32, 124, 124, 32] ++ wrapOperand r andRight)

theorem orString_render (l r : List (BitVec 8)) (andLeft andRight : Bool) :
    orString (some (l, andLeft)) (some (r, andRight)) =
      .ok ((if andLeft then [40] ++ l ++ [41] else l) ++ [32, 124, 124, 32] ++
        (if andRight then [40] ++ r ++ [41] else r)) := by
  cases andLeft <;> cases andRight <;> rfl

theorem orString_operandPanic (operand : Option (List (BitVec 8) × Bool)) :
    orString none operand = .error () ∧ orString operand none = .error () := by
  cases operand with
  | none => exact ⟨rfl, rfl⟩
  | some value => cases value; exact ⟨rfl, rfl⟩

end GoLean.Go.Build.Constraint
