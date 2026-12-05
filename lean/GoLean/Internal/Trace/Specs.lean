namespace GoLean.Internal.Trace.Version

/-- Go 1.27.0 internal/trace/version/version.go:27–44.
The full tracev2 specification table is a parameter. Each version selects
the indicated prefix, with none representing a nil Go slice. -/
def specs (version : BitVec 32) (table : List α) : Option (List α) :=
  match version.toNat with
  | 22 => some (table.take 45)
  | 23 => some (table.take 50)
  | 25 => some (table.take 52)
  | 26 => some table
  | _ => none

theorem specs_cutoffs (table : List α) :
    specs 22 table = some (table.take 45) ∧
    specs 23 table = some (table.take 50) ∧
    specs 25 table = some (table.take 52) ∧
    specs 26 table = some table := by
  exact ⟨rfl, rfl, rfl, rfl⟩

theorem specs_absent (version : BitVec 32) (table : List α)
    (v22 : version.toNat ≠ 22) (v23 : version.toNat ≠ 23)
    (v25 : version.toNat ≠ 25) (v26 : version.toNat ≠ 26) :
    specs version table = none := by
  unfold specs
  split <;> simp_all

end GoLean.Internal.Trace.Version
