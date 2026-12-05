namespace GoLean.Go.Types.CheckerExclude

inductive Mode where
  | invalid
  | noValue
  | builtin
  | typeExpression
  | ordinary (tag : Nat)
  deriving DecidableEq, Repr

structure ModeSet where
  noValue : Bool
  builtin : Bool
  typeExpression : Bool

structure Operand (Payload : Type) where
  mode : Mode
  position : Nat
  payload : Payload

inductive Reason where
  | requiresValue
  | requiresValueOrType
  | uncalledBuiltin
  | notExpression
  deriving DecidableEq, Repr

structure Diagnostic where
  reason : Reason
  position : Nat
  deriving DecidableEq, Repr

private def reason (excluded : ModeSet) : Mode → Option Reason
  | .noValue =>
    if excluded.noValue then
      some (if excluded.typeExpression then .requiresValue else .requiresValueOrType)
    else none
  | .builtin => if excluded.builtin then some .uncalledBuiltin else none
  | .typeExpression => if excluded.typeExpression then some .notExpression else none
  | _ => none

/-- Go 1.27.0, go/types/expr.go:1351–1376 and operand.go:82–84.
Masks contain only the no-value, builtin and type-expression bits.
Type, constant, builtin and expression metadata survive invalidation. -/
def checkerExclude {Payload : Type} (excluded : ModeSet) (operand : Operand Payload) :
    Operand Payload × Option Diagnostic :=
  match reason excluded operand.mode with
  | none => (operand, none)
  | some why => ({operand with mode := .invalid}, some ⟨why, operand.position⟩)

theorem checkerExclude_payload {Payload : Type} (mask : ModeSet) (operand : Operand Payload) :
    (checkerExclude mask operand).1.payload = operand.payload ∧
    (checkerExclude mask operand).1.position = operand.position := by
  unfold checkerExclude
  split <;> exact ⟨rfl, rfl⟩

theorem checkerExclude_empty {Payload : Type} (operand : Operand Payload) :
    checkerExclude ⟨false, false, false⟩ operand = (operand, none) := by
  cases operand with
  | mk mode position data =>
    cases mode <;> rfl

theorem checkerExclude_noValue {Payload : Type} (p : Nat) (data : Payload) (b t : Bool) :
    checkerExclude ⟨true, b, t⟩ ⟨.noValue, p, data⟩ =
      (⟨.invalid, p, data⟩, some ⟨if t then .requiresValue else .requiresValueOrType, p⟩) := by
  rfl

theorem checkerExclude_builtin {Payload : Type} (p : Nat) (data : Payload) (n b t : Bool) :
    checkerExclude ⟨n, b, t⟩ ⟨.builtin, p, data⟩ =
      if b then (⟨.invalid, p, data⟩, some ⟨.uncalledBuiltin, p⟩) else (⟨.builtin, p, data⟩, none) := by
  cases b <;> rfl

theorem checkerExclude_typeExpression {Payload : Type} (p : Nat) (data : Payload) (n b t : Bool) :
    checkerExclude ⟨n, b, t⟩ ⟨.typeExpression, p, data⟩ =
      if t then (⟨.invalid, p, data⟩, some ⟨.notExpression, p⟩) else (⟨.typeExpression, p, data⟩, none) := by
  cases t <;> rfl

theorem checkerExclude_ordinary {Payload : Type} (mask : ModeSet) (id p : Nat) (data : Payload) :
    checkerExclude mask ⟨.ordinary id, p, data⟩ = (⟨.ordinary id, p, data⟩, none) := rfl

end GoLean.Go.Types.CheckerExclude
