import GoLean.Reflect.TypeElem

namespace GoLean.Reflect.TypeKey

open GoLean.Reflect.TypeElem (Descriptor)

/-- Go 1.27.0, src/reflect/map.go:16–22. Map descriptors return their
original key descriptor, independent of the element descriptor. -/
def typeKey (t : Descriptor) : Except String Nat :=
  if t.kind == 21 then .ok t.mapKey
  else .error ("reflect: Key of non-map type " ++ t.name)

theorem typeKey_map (element key : Nat) (name : String) :
    typeKey ⟨21, element, key, name⟩ = .ok key := rfl

theorem typeKey_element_independent (first second key : Nat) (name : String) :
    typeKey ⟨21, first, key, name⟩ = typeKey ⟨21, second, key, name⟩ := rfl

theorem typeKey_nonmap (kind element key : Nat) (name : String) (nonmap : kind ≠ 21) :
    typeKey ⟨kind, element, key, name⟩ = .error ("reflect: Key of non-map type " ++ name) := by
  simp only [typeKey, beq_iff_eq, ite_eq_right nonmap]

end GoLean.Reflect.TypeKey
