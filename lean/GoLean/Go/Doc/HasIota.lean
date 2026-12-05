import Std

namespace GoLean.Go.Doc

/-- The two identifier fields read by Go; names are raw string bytes. -/
structure IotaIdent where
  name : List UInt8
  unbound : Bool

private def iotaName : List UInt8 := [105, 111, 116, 97]

/-- Go 1.27.0 src/go/doc/example.go:495–504. The input is the finite
preorder of a well-formed spec, with non-identifier nodes projected to none. -/
def hasIota : List (Option IotaIdent) → Bool
  | [] => false
  | none :: rest => hasIota rest
  | some id :: rest =>
    if id.name == iotaName && id.unbound then true else hasIota rest

theorem hasIota_iff (nodes : List (Option IotaIdent)) :
    hasIota nodes = true ↔
      ∃ id, some id ∈ nodes ∧ id.name = [105, 111, 116, 97] ∧ id.unbound = true := by
  induction nodes with
  | nil => simp [hasIota]
  | cons node rest ih =>
    cases node with
    | none => simpa [hasIota] using ih
    | some id =>
      have criterion : (id.name == iotaName && id.unbound) = true ↔
          id.name = [105, 111, 116, 97] ∧ id.unbound = true := by simp [iotaName]
      by_cases hit : id.name = [105, 111, 116, 97] ∧ id.unbound = true
      · have test : (id.name == iotaName && id.unbound) = true := criterion.mpr hit
        simp only [hasIota, test, ite_true, true_iff, List.mem_cons]
        exact ⟨id, Or.inl rfl, hit.1, hit.2⟩
      · have test : (id.name == iotaName && id.unbound) = false := by
          exact Bool.eq_false_iff.mpr (fun h => hit (criterion.mp h))
        simp only [hasIota, test, Bool.false_eq_true, ite_false, ih]
        constructor
        · rintro ⟨j, hj, hname, hunbound⟩
          exact ⟨j, List.mem_cons_of_mem _ hj, hname, hunbound⟩
        · rintro ⟨j, hj, hname, hunbound⟩
          rcases List.mem_cons.mp hj with equal | later
          · cases Option.some.inj equal
            exact False.elim (hit ⟨hname, hunbound⟩)
          · exact ⟨j, later, hname, hunbound⟩

end GoLean.Go.Doc
