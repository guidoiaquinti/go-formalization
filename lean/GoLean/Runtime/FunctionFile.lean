import Init.Data.List.Lemmas

namespace GoLean.Runtime.FunctionFile

/-- Select a file in bounded compilation-unit metadata. -/
def fileName (compilationUnit : Option Nat) (file : Nat) (offsets names : List Nat) : List Nat :=
  match compilationUnit with
  | none => [63]
  | some unit =>
    match offsets[unit + file]? with
    | none => [63]
    | some offset =>
      if offset == 4294967295 then [63]
      else (names.drop offset).takeWhile (· != 0)

theorem fileName_missing (file : Nat) (offsets names : List Nat) :
    fileName none file offsets names = [63] := rfl

theorem fileName_sentinel (unit file : Nat) (offsets names : List Nat)
    (entry : offsets[unit + file]? = some 4294967295) :
    fileName (some unit) file offsets names = [63] := by
  simp [fileName, entry]

theorem fileName_selected (unit file : Nat) (offsets before name after : List Nat)
    (entry : offsets[unit + file]? = some before.length)
    (valid : before.length ≠ 4294967295)
    (raw : ∀ b ∈ name, (b != 0) = true) :
    fileName (some unit) file offsets (before ++ name ++ 0 :: after) = name := by
  simp only [fileName, entry, beq_iff_eq, valid, ite_false]
  rw [List.append_assoc, List.drop_left]
  simp [List.takeWhile_append_of_pos raw]

end GoLean.Runtime.FunctionFile
