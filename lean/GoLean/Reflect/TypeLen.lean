namespace GoLean.Reflect.TypeLen

inductive Descriptor where
  | array (length elementBytes : Nat)
  | other (name : String)

/-- Go 1.27.0, src/reflect/type.go:804–810. On a valid array
descriptor the stored length fits Go int. The result is independent
of the element size, including zero-sized elements. -/
def typeLen : Descriptor → Except String Nat
  | .array length _ => .ok length
  | .other name => .error ("reflect: Len of non-array type " ++ name)

theorem typeLen_array (length elementBytes : Nat) :
    typeLen (.array length elementBytes) = .ok length := rfl

theorem typeLen_element_independent (length firstBytes secondBytes : Nat) :
    typeLen (.array length firstBytes) = typeLen (.array length secondBytes) := rfl

theorem typeLen_nonarray (name : String) :
    typeLen (.other name) = .error ("reflect: Len of non-array type " ++ name) := rfl

end GoLean.Reflect.TypeLen
