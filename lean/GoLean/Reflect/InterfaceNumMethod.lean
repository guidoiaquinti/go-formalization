namespace GoLean.Reflect.InterfaceNumMethod

/-- Go 1.27.0, src/reflect/type.go:1047. Presence projects the receiver
pointer; the Boolean list represents the full table's method visibility. -/
def interfaceNumMethod (methodTable : Option (List Bool)) : Except Unit Nat :=
  match methodTable with
  | none => .error ()
  | some methods => .ok methods.length

theorem interfaceNumMethod_nil : interfaceNumMethod none = .error () := rfl

theorem interfaceNumMethod_all (methods : List Bool) :
    interfaceNumMethod (some methods) = .ok methods.length := rfl

theorem interfaceNumMethod_append (methods : List Bool) (exported : Bool) :
    interfaceNumMethod (some (methods ++ [exported])) = .ok (methods.length + 1) := by
  simp [interfaceNumMethod]

end GoLean.Reflect.InterfaceNumMethod
