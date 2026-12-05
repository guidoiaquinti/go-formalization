namespace GoLean.Reflect.InterfaceMethod

structure Entry where
  name : Nat
  exported : Bool
  explicitPath : Nat
  typeIdentity : Nat

structure Method where
  name : Nat
  packagePath : Nat
  typeIdentity : Nat
  index : Nat

/-- Go 1.27.0, src/reflect/type.go:1028–1044. None denotes the zero
Method; path identity 0 denotes the empty package path. Func is invalid
on every branch for an interface descriptor. -/
def interfaceMethod (owner : Nat) (methods : List Entry) (index : Int) : Option Method :=
  if index < 0 then none else
    (methods[index.toNat]?).map fun entry =>
      ⟨entry.name, if entry.exported then 0 else
        if entry.explicitPath == 0 then owner else entry.explicitPath,
        entry.typeIdentity, index.toNat⟩

theorem interfaceMethod_negative (owner : Nat) (methods : List Entry) (index : Int)
    (negative : index < 0) : interfaceMethod owner methods index = none := by
  simp [interfaceMethod, negative]

theorem interfaceMethod_out_of_bounds (owner index : Nat) (methods : List Entry)
    (outside : methods.length ≤ index) :
    interfaceMethod owner methods (Int.ofNat index) = none := by
  simp [interfaceMethod, List.getElem?_eq_none outside]

theorem interfaceMethod_exported (owner index name path typeIdentity : Nat) (methods : List Entry)
    (entry : methods[index]? = some ⟨name, true, path, typeIdentity⟩) :
    interfaceMethod owner methods (Int.ofNat index) = some ⟨name, 0, typeIdentity, index⟩ := by
  simp [interfaceMethod, entry]

theorem interfaceMethod_hidden (owner index name path typeIdentity : Nat) (methods : List Entry)
    (entry : methods[index]? = some ⟨name, false, path, typeIdentity⟩) :
    interfaceMethod owner methods (Int.ofNat index) =
      some ⟨name, if path == 0 then owner else path, typeIdentity, index⟩ := by
  simp [interfaceMethod, entry]

end GoLean.Reflect.InterfaceMethod
