import GoLean.Runtime.ModuleFunctionName

namespace GoLean.Runtime.SourceFunctionName

/-- Name bytes from a source-function descriptor with optional module metadata. -/
def name (metadata : Option (List Nat)) (offset : Nat) : List Nat :=
  match metadata with
  | none => []
  | some table => ModuleFunctionName.funcName offset table

theorem name_missing (offset : Nat) : name none offset = [] := rfl

theorem name_zero (metadata : Option (List Nat)) : name metadata 0 = [] := by
  cases metadata <;> simp [name, ModuleFunctionName.funcName_zero]

theorem name_bytes (before bytes after : List Nat) (nonzero : before.length ≠ 0)
    (raw : ∀ b ∈ bytes, (b != 0) = true) :
    name (some (before ++ bytes ++ 0 :: after)) before.length = bytes :=
  ModuleFunctionName.funcName_bytes before bytes after nonzero raw

end GoLean.Runtime.SourceFunctionName
