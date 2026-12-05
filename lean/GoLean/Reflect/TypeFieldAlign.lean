namespace GoLean.Reflect.TypeFieldAlign

structure Descriptor where
  variableAlignment : BitVec 8
  fieldAlignment : BitVec 8

/-- Go 1.27.0, src/reflect/type.go:624 and src/internal/abi/type.go:470.
The ABI accessor widens the stored byte for struct-field alignment. -/
def typeFieldAlign (t : Descriptor) : Nat := t.fieldAlignment.toNat

theorem typeFieldAlign_projection (variableAlignment fieldAlignment : BitVec 8) :
    typeFieldAlign ⟨variableAlignment, fieldAlignment⟩ = fieldAlignment.toNat := rfl

theorem typeFieldAlign_variable_independent (first second fieldAlignment : BitVec 8) :
    typeFieldAlign ⟨first, fieldAlignment⟩ = typeFieldAlign ⟨second, fieldAlignment⟩ := rfl

end GoLean.Reflect.TypeFieldAlign
