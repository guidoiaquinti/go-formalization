namespace GoLean.Go.Types.CheckerSingleValue

inductive Mode where
  | invalid
  | computed
  | ordinary (tag : Nat)
  deriving DecidableEq, Repr

inductive Shape where
  | scalar
  | multiple (additionalResults : Nat)
  deriving DecidableEq, Repr

structure Operand (Payload : Type) where
  mode : Mode
  shape : Shape
  position : Nat
  payload : Payload

structure Diagnostic where
  position : Nat
  deriving DecidableEq, Repr

/-- Go 1.27.0, go/types/expr.go:1378–1388. In ordinary operands a
tuple conveys two results plus zero or more additional results. The
diagnostic represents TooManyValues in a single-value context. -/
def checkerSingleValue {Payload : Type} (operand : Operand Payload) :
    Operand Payload × Option Diagnostic :=
  match operand.mode, operand.shape with
  | .computed, .multiple _ =>
    ({operand with mode := .invalid}, some ⟨operand.position⟩)
  | _, _ => (operand, none)

theorem checkerSingleValue_tuple {Payload : Type} (pos n : Nat) (data : Payload) :
    checkerSingleValue ⟨.computed, .multiple n, pos, data⟩ =
      (⟨.invalid, .multiple n, pos, data⟩, some ⟨pos⟩) := rfl

theorem checkerSingleValue_scalar {Payload : Type} (mode : Mode) (pos : Nat) (data : Payload) :
    checkerSingleValue ⟨mode, .scalar, pos, data⟩ = (⟨mode, .scalar, pos, data⟩, none) := by
  cases mode <;> rfl

theorem checkerSingleValue_metadata {Payload : Type} (operand : Operand Payload) :
    (checkerSingleValue operand).1.shape = operand.shape ∧
    (checkerSingleValue operand).1.position = operand.position ∧
    (checkerSingleValue operand).1.payload = operand.payload := by
  cases operand with
  | mk mode shape pos data =>
    cases mode <;> cases shape <;> exact ⟨rfl, rfl, rfl⟩

end GoLean.Go.Types.CheckerSingleValue
