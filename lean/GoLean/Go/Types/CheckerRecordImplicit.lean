namespace GoLean.Go.Types.CheckerRecordImplicit

abbrev Bindings := Nat → Option Nat
abbrev State := Option Bindings

/-- None in an argument represents a nil Go interface. A typed nil behind
    a nonnil interface can use an ordinary projected identity. -/
def record (before : State) (node obj : Option Nat) : Bool × State :=
  match node, obj with
  | some k, some v =>
    (false, before.map fun old query => if query = k then some v else old query)
  | _, _ => (true, before)

theorem exact_panic (before : State) (node obj : Option Nat) :
    (record before node obj).1 = (node.isNone || obj.isNone) := by
  cases node <;> cases obj <;> rfl

theorem preserves_after_panic (before : State) (node obj : Option Nat)
    (invalid : node.isNone || obj.isNone) : (record before node obj).2 = before := by
  cases node <;> cases obj <;> simp_all [record]

theorem disabled (node obj : Option Nat) : (record none node obj).2 = none := by
  cases node <;> cases obj <;> rfl

theorem writes_object (old : Bindings) (k v : Nat) :
    ((record (some old) (some k) (some v)).2.bind fun after => after k) = some v := by
  simp [record]

theorem preserves_other (old : Bindings) (k v query : Nat) (different : query ≠ k) :
    ((record (some old) (some k) (some v)).2.bind fun after => after query) = old query := by
  simp [record, different]

end GoLean.Go.Types.CheckerRecordImplicit
