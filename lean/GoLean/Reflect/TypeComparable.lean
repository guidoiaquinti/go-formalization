import Init.Omega

namespace GoLean.Reflect.TypeComparable

inductive Shape where
  | scalar (kind : Nat)
  | array (length : Nat) (element : Shape)
  | noFields
  | field (head rest : Shape)

/-- Go 1.27.0, src/reflect/type.go:1483–1485. The native accessor
tests for installed equality metadata. For genuine descriptors,
the projection characterizes the corresponding type-level equality
operator; the dynamic content of an interface is not part of this test. -/
def typeComparable : Shape → Bool
  | .scalar kind => [1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,18,20,22,24,26].contains kind
  | .array _ element => typeComparable element
  | .noFields => true
  | .field head rest => typeComparable head && typeComparable rest

/-- Bool and every numeric kind have type-level equality. Among the
remaining nonaggregate kinds, only channels, interfaces, pointers,
strings and unsafe pointers have type-level equality. -/
theorem typeComparable_scalar (kind : Nat) :
    typeComparable (.scalar kind) = true ↔
      (1 ≤ kind ∧ kind ≤ 16) ∨ kind = 18 ∨ kind = 20 ∨ kind = 22 ∨
        kind = 24 ∨ kind = 26 := by
  unfold typeComparable
  rw [List.contains_iff_mem]
  simp only [List.mem_cons, List.not_mem_nil, or_false]
  omega

theorem typeComparable_empty_struct : typeComparable .noFields = true := rfl

theorem typeComparable_interface : typeComparable (.scalar 20) = true := rfl
theorem typeComparable_array (length : Nat) (element : Shape) :
    typeComparable (.array length element) = typeComparable element := rfl
theorem typeComparable_struct (first rest : Shape) :
    typeComparable (.field first rest) = true ↔
      typeComparable first = true ∧ typeComparable rest = true := by
  simp [typeComparable]
theorem typeComparable_empty_uncomparable_array :
    typeComparable (.array 0 (.scalar 23)) = false := rfl

end GoLean.Reflect.TypeComparable
