namespace GoLean.Go.Types.OperandInvalidate

structure Operand (α : Type) where
  mode : BitVec 8
  metadata : α

/-- Go 1.27.0 go/types/operand.go:79–81. Only the addressing mode is changed. -/
def invalidate : Option (Operand α) → Except Unit (Operand α)
  | none => .error ()
  | some value => .ok { value with mode := 0 }

theorem invalidate_mode (value : Operand α) :
    invalidate (some value) = .ok ⟨0, value.metadata⟩ := rfl

theorem invalidate_nil : invalidate (α := α) none = .error () := rfl

end GoLean.Go.Types.OperandInvalidate
