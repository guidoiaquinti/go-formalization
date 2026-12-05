import GoLean.Reflect.TypeFieldAlign

namespace GoLean.Reflect.TypeAlign

open GoLean.Reflect.TypeFieldAlign (Descriptor)

/-- Go 1.27.0, src/reflect/type.go:622 and src/internal/abi/type.go:468.
The ABI accessor widens the stored byte for variable alignment. -/
def typeAlign (t : Descriptor) : Nat := t.variableAlignment.toNat

theorem typeAlign_projection (variableAlignment fieldAlignment : BitVec 8) :
    typeAlign ⟨variableAlignment, fieldAlignment⟩ = variableAlignment.toNat := rfl

theorem typeAlign_field_independent (variableAlignment first second : BitVec 8) :
    typeAlign ⟨variableAlignment, first⟩ = typeAlign ⟨variableAlignment, second⟩ := rfl

end GoLean.Reflect.TypeAlign
