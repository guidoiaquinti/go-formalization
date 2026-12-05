namespace GoLean.Reflect.TypeKind

structure Descriptor where
  storedKind : BitVec 8
  flags : BitVec 8

/-- Go 1.27.0, src/reflect/type.go:626 and src/internal/abi/type.go:197.
The kind is stored separately from TFlag and forwarded unchanged. -/
def typeKind (t : Descriptor) : Nat := t.storedKind.toNat

theorem typeKind_projection (storedKind flags : BitVec 8) :
    typeKind ⟨storedKind, flags⟩ = storedKind.toNat := rfl

theorem typeKind_flags_independent (storedKind firstFlags secondFlags : BitVec 8) :
    typeKind ⟨storedKind, firstFlags⟩ = typeKind ⟨storedKind, secondFlags⟩ := rfl

end GoLean.Reflect.TypeKind
