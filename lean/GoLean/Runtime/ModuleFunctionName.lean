import GoLean.Runtime.RawFunctionName

namespace GoLean.Runtime.ModuleFunctionName

/-- Name bytes from a module table. Offset zero is reserved. -/
def funcName (offset : Nat) (table : List Nat) : List Nat :=
  RawFunctionName.funcname true offset table

theorem funcName_zero (table : List Nat) : funcName 0 table = [] :=
  RawFunctionName.funcname_zero true table

theorem funcName_bytes (before name after : List Nat) (nonzero : before.length ≠ 0)
    (raw : ∀ b ∈ name, (b != 0) = true) :
    funcName before.length (before ++ name ++ 0 :: after) = name :=
  RawFunctionName.funcname_bytes before name after nonzero raw

end GoLean.Runtime.ModuleFunctionName
