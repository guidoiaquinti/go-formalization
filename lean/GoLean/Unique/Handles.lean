namespace GoLean.Unique

/-- Handles are represented by indices into a table of live representatives.
Go 1.27.0 unique/handle.go:33–52, for a single type and sequential calls. -/
def make (equal : α → α → Bool) (live : Array α) (input : α) : Nat × Array α :=
  match live.toList.findIdx? (fun prior => equal prior input) with
  | some i => (i,live)
  | none => (live.size,live.push input)

/-- Go 1.27.0 unique/handle.go:26–28. An absent handle models the nil
dereference of the zero Go handle. Representative copies are shallow. -/
def value (live : Array α) (handle : Option Nat) : Option α :=
  handle.bind (fun i => live[i]?)

theorem make_empty (equal : α → α → Bool) (input : α) :
    make equal #[] input = (0,#[input]) := rfl

theorem value_zero (live : Array α) : value live none = none := rfl

end GoLean.Unique
