namespace GoLean.Maps.CloneDelete

/-- The flag records a fresh map allocation; entry values are assigned unchanged. -/
def clone (entries : Option (List (K × V))) : Option (List (K × V)) × Bool :=
  (entries, entries.isSome)

def deleteFunc (entries : Option (List (K × V))) (del : K → V → Bool) :
    Option (List (K × V)) :=
  entries.map fun values => values.filter fun (k, v) => !del k v

theorem clone_nil : clone (none : Option (List (K × V))) = (none, false) := rfl
theorem clone_some (entries : List (K × V)) :
    clone (some entries) = (some entries, true) := rfl

theorem deleteFunc_nil (del : K → V → Bool) :
    deleteFunc none del = none := rfl

theorem deleteFunc_keep (entries : List (K × V)) (del : K → V → Bool) (entry : K × V) :
    entry ∈ (deleteFunc (some entries) del).getD [] ↔
      entry ∈ entries ∧ del entry.1 entry.2 = false := by
  simp [deleteFunc, List.mem_filter]

theorem deleteFunc_some (entries : List (K × V)) (del : K → V → Bool) :
    deleteFunc (some entries) del = some (entries.filter fun (k, v) => !del k v) := rfl

/-- The runtime entry requires a nonnil map; the public wrapper guards nil. -/
def clonePrivate (entries : Option (List (K × V))) : Option (List (K × V)) :=
  entries

theorem clonePrivate_nil : clonePrivate (none : Option (List (K × V))) = none := rfl
theorem clonePrivate_some (entries : List (K × V)) :
    clonePrivate (some entries) = some entries := rfl

end GoLean.Maps.CloneDelete
