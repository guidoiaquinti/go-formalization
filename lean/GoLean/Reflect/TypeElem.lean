namespace GoLean.Reflect.TypeElem

structure Descriptor where
  kind : Nat
  element : Nat
  mapKey : Nat
  name : String

private def elementKinds : List Nat := [17,18,21,22,23]

/-- Go 1.27.0, src/reflect/type.go:760–770. Return the original
element type descriptor for valid composite kinds. Other kinds
report the display name of the receiver. -/
def typeElem (t : Descriptor) : Except String Nat :=
  if elementKinds.contains t.kind then .ok t.element
  else .error ("reflect: Elem of invalid type " ++ t.name)

theorem typeElem_descriptor (kind element key : Nat) (name : String)
    (supported : kind ∈ ([17,18,21,22,23] : List Nat)) :
    typeElem ⟨kind, element, key, name⟩ = .ok element := by
  simp [typeElem, elementKinds, supported]

theorem typeElem_map_element (element key : Nat) (name : String) :
    typeElem ⟨21, element, key, name⟩ = .ok element := rfl

theorem typeElem_noncomposite (kind element key : Nat) (name : String)
    (unsupported : kind ∉ ([17,18,21,22,23] : List Nat)) :
    typeElem ⟨kind, element, key, name⟩ =
      .error ("reflect: Elem of invalid type " ++ name) := by
  simp [typeElem, elementKinds, unsupported]

end GoLean.Reflect.TypeElem
