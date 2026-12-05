namespace GoLean.Go.Types.OperandPos

structure Operand (ε : Type) where
  mode : BitVec 8
  expression : Option (Unit → Except ε Int)

inductive PositionOutcome (ε : Type) where
  | position (value : Int)
  | receiverPanic
  | expressionPanic (value : ε)

/-- Go 1.27.0, go/types/operand.go:85–91. The Boolean records whether the
expression's Pos callback is invoked. The mode byte does not select a branch. -/
def operandPos (receiver : Option (Operand ε)) : Bool × PositionOutcome ε :=
  match receiver with
  | none => (false, .receiverPanic)
  | some value =>
    match value.expression with
    | none => (false, .position 0)
    | some pos =>
      (true, match pos () with
        | .ok point => .position point
        | .error panicValue => .expressionPanic panicValue)

theorem operandPos_nil : operandPos (ε := ε) none = (false, .receiverPanic) := rfl

theorem operandPos_noExpression (mode : BitVec 8) :
    operandPos (ε := ε) (some ⟨mode, none⟩) = (false, .position 0) := rfl

theorem operandPos_delegates (mode : BitVec 8) (pos : Unit → Except ε Int) :
    operandPos (some ⟨mode, some pos⟩) =
      match pos () with
      | .ok point => (true, .position point)
      | .error failure => (true, .expressionPanic failure) := by
  cases h : pos () <;> simp [operandPos, h]

end GoLean.Go.Types.OperandPos
