namespace GoLean.Reflect.TypeSize

structure Descriptor (width : Nat) where
  storedSize : BitVec width
  alignment : BitVec 8

/-- Go 1.27.0, src/reflect/type.go:609 and src/internal/abi/type.go:465.
The accessor forwards the stored unsigned native-word size. -/
def typeSize {width : Nat} (t : Descriptor width) : BitVec width := t.storedSize

theorem typeSize_projection {width : Nat} (storedSize : BitVec width) (alignment : BitVec 8) :
    typeSize ⟨storedSize, alignment⟩ = storedSize := rfl

theorem typeSize_alignment_independent {width : Nat}
    (storedSize : BitVec width) (first second : BitVec 8) :
    typeSize ⟨storedSize, first⟩ = typeSize ⟨storedSize, second⟩ := rfl

end GoLean.Reflect.TypeSize
