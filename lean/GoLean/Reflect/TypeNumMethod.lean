namespace GoLean.Reflect.TypeNumMethod

/-- Method-table lengths as used by Go 1.27.0, src/reflect/type.go:636–642.
The interface and concrete descriptors read different tables. -/
def typeNumMethod (isInterface : Bool) (interfaceMethods exportedMethods : Nat) : Nat :=
  if isInterface then interfaceMethods else exportedMethods

theorem typeNumMethod_interface (exported unexported separate : Nat) :
    typeNumMethod true (exported + unexported) separate = exported + unexported := rfl

theorem typeNumMethod_concrete (table exported : Nat) :
    typeNumMethod false table exported = exported := rfl

end GoLean.Reflect.TypeNumMethod
