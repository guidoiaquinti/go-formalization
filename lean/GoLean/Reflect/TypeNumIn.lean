namespace GoLean.Reflect.TypeNumIn

inductive Descriptor where
  | function (inputs outputs : BitVec 16) (variadic : Bool)
  | other (name : String)

/-- Go 1.27.0, src/reflect/type.go:828–834 and src/internal/abi/type.go.
NumIn returns the input slot count. The variadic parameter occupies
one input slot, and output count and flags are independent metadata. -/
def typeNumIn : Descriptor → Except String Nat
  | .function inputs _ _ => .ok inputs.toNat
  | .other name => .error ("reflect: NumIn of non-func type " ++ name)

theorem typeNumIn_function (inputs outputs : BitVec 16) (variadic : Bool) :
    typeNumIn (.function inputs outputs variadic) = .ok inputs.toNat := rfl

theorem typeNumIn_independent (inputs firstOutputs secondOutputs : BitVec 16)
    (firstVariadic secondVariadic : Bool) :
    typeNumIn (.function inputs firstOutputs firstVariadic) =
      typeNumIn (.function inputs secondOutputs secondVariadic) := rfl

theorem typeNumIn_nonfunction (name : String) :
    typeNumIn (.other name) = .error ("reflect: NumIn of non-func type " ++ name) := rfl

end GoLean.Reflect.TypeNumIn
