namespace GoLean.Runtime.SourceFunctionDescriptor

structure Fields where
  moduleIdentity : Nat
  nameOffset : Int
  startLine : Int
  functionID : Nat

/-- Zero module identity represents nil; positive identities distinguish pointers. -/
def srcFunc (hasFunction : Bool) (fields : Fields) : Fields :=
  if hasFunction then fields else ⟨0, 0, 0, 0⟩

theorem srcFunc_missing (fields : Fields) :
    srcFunc false fields = ⟨0, 0, 0, 0⟩ := rfl

theorem srcFunc_present (fields : Fields) : srcFunc true fields = fields := rfl

end GoLean.Runtime.SourceFunctionDescriptor
