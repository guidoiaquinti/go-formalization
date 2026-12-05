namespace GoLean.Go.Types.OperandType

structure Operand (α : Type) where
  mode : BitVec 8
  storedType : α

/-- Go 1.27.0 go/types/operand.go:71–73. Return the type interface as stored. -/
def operandType : Option (Operand α) → Except Unit α
  | none => .error ()
  | some value => .ok value.storedType

theorem operandType_stored (mode : BitVec 8) (storedType : α) :
    operandType (some ⟨mode, storedType⟩) = .ok storedType := rfl

theorem operandType_nil : operandType (α := α) none = .error () := rfl

end GoLean.Go.Types.OperandType
