namespace GoLean.Go.Types.ContextGetID

structure Context where
  ids : Nat → Option Nat
  nextID : Nat

def initial : Context := ⟨fun _ => none, 0⟩

/-- Go 1.27.0, go/types/context.go:136–147. Look up the
reference-keyed ID before incrementing the context-local counter. -/
def getID (context : Context) (reference : Nat) : Nat × Context :=
  match context.ids reference with
  | some id => (id, context)
  | none => (context.nextID,
    ⟨fun key => if key == reference then some context.nextID else context.ids key, context.nextID + 1⟩)

theorem existing_key (context : Context) (reference id : Nat) (found : context.ids reference = some id) :
    getID context reference = (id, context) := by
  simp [getID, found]

theorem fresh_key (context : Context) (reference : Nat) (missing : context.ids reference = none) :
    let (id, result) := getID context reference
    id = context.nextID ∧ result.nextID = context.nextID + 1 ∧ result.ids reference = some id := by
  simp [getID, missing]

theorem other_keys (context : Context) (reference other : Nat) (different : other ≠ reference) :
    (getID context reference).2.ids other = context.ids other := by
  cases h : context.ids reference <;> simp [getID, h, different]

theorem repeated_key (context : Context) (reference : Nat) :
    let (id, result) := getID context reference
    getID result reference = (id, result) := by
  cases found : context.ids reference <;> simp [getID, found]

end GoLean.Go.Types.ContextGetID
