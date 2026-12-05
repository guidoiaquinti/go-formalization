namespace GoLean.Reflect.TypeMethod

structure Signature where
  inputs : List Nat
  outputs : List Nat
  variadic : Bool

structure Entry where
  name : Nat
  signature : Signature

structure Method where
  name : Nat
  path : Nat
  index : Nat
  hasFunction : Bool
  signature : Signature

inductive Descriptor where
  | interface (lookup : Int → Option Method)
  | concrete (receiver : Nat) (exported : List Entry)

/-- Go 1.27.0, src/reflect/type.go:644–676. Interface descriptors
delegate indexed lookup. For concrete descriptors, the resolved method
signature contributes inputs and outputs, and the receiver is prepended. -/
def typeMethod (descriptor : Descriptor) (index : Int) : Except Unit (Option Method) :=
  match descriptor with
  | .interface lookup => .ok (lookup index)
  | .concrete receiver exported =>
    if index < 0 then .error () else
      match exported[index.toNat]? with
      | none => .error ()
      | some entry => .ok (some ⟨entry.name, 0, index.toNat, true,
        {entry.signature with inputs := receiver :: entry.signature.inputs}⟩)

theorem typeMethod_interface (lookup : Int → Option Method) (index : Int) :
    typeMethod (.interface lookup) index = .ok (lookup index) := rfl

theorem typeMethod_negative (receiver : Nat) (exported : List Entry) (index : Int)
    (negative : index < 0) : typeMethod (.concrete receiver exported) index = .error () := by
  simp [typeMethod, negative]

theorem typeMethod_outside (receiver index : Nat) (exported : List Entry)
    (outside : exported.length ≤ index) :
    typeMethod (.concrete receiver exported) (Int.ofNat index) = .error () := by
  simp [typeMethod, List.getElem?_eq_none outside]

theorem typeMethod_concrete (receiver index name : Nat) (exported : List Entry)
    (inputs outputs : List Nat) (variadic : Bool)
    (entry : exported[index]? = some ⟨name, ⟨inputs, outputs, variadic⟩⟩) :
    typeMethod (.concrete receiver exported) (Int.ofNat index) =
      .ok (some ⟨name, 0, index, true, ⟨receiver :: inputs, outputs, variadic⟩⟩) := by
  simp [typeMethod, entry]

end GoLean.Reflect.TypeMethod
