namespace GoLean.Reflect.CanRangeFunc

structure Callback where
  inputs : Nat
  outputs : Nat
  variadic : Bool
  plainBoolResult : Bool

structure Signature where
  inputs : Nat
  outputs : Nat
  variadic : Bool
  callback : Option Callback

/-- Go 1.27.0, src/reflect/type.go:928–945. The source compares
encoded output counts, whose high bit represents variadic signatures.
This projection expresses that bit as the public variadic property. -/
def canRangeFunc (outer : Option Signature) (arity : Nat) : Bool :=
  match outer with
  | none => false
  | some signature =>
    signature.inputs == 1 && signature.outputs == 0 && !signature.variadic &&
      match signature.callback with
      | none => false
      | some callback =>
        callback.inputs == arity && callback.outputs == 1 &&
          !callback.variadic && callback.plainBoolResult

theorem canRangeFunc_func (inputs outputs arity : Nat) (variadic : Bool) (callback : Callback) :
    canRangeFunc (some ⟨inputs, outputs, variadic, some callback⟩) arity = true ↔
      inputs = 1 ∧ outputs = 0 ∧ variadic = false ∧ callback.inputs = arity ∧
        callback.outputs = 1 ∧ callback.variadic = false ∧ callback.plainBoolResult = true := by
  simp [canRangeFunc, and_assoc]

theorem canRangeFunc_no_callback (inputs outputs arity : Nat) (variadic : Bool) :
    canRangeFunc (some ⟨inputs, outputs, variadic, none⟩) arity = false := by
  simp [canRangeFunc]

theorem canRangeFunc_nonfunc (arity : Nat) :
    canRangeFunc none arity = false := rfl

theorem canRangeFunc_callback_variadic (arity : Nat) (boolResult : Bool) :
    canRangeFunc (some ⟨1, 0, false, some ⟨arity, 1, true, boolResult⟩⟩) arity = false := by
  simp [canRangeFunc]

end GoLean.Reflect.CanRangeFunc
