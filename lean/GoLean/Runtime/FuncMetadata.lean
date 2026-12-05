namespace GoLean.Runtime.FuncMetadata

/-- Resolved module metadata for a genuine non-inlined descriptor.
Go 1.27.0 src/runtime/symtab.go:808–846. The name is already in its
printable form and the table contains only valid PCs in this function. -/
structure Descriptor where
  entry : Nat
  name : String
  positions : List (Nat × String × Nat)

def entry (descriptor : Option Descriptor) : Option Nat :=
  descriptor.map Descriptor.entry

def name (descriptor : Option Descriptor) : String :=
  (descriptor.map Descriptor.name).getD ""

def fileLine (descriptor : Option Descriptor) (pc : Nat) : Option (String × Nat) := do
  let d ← descriptor
  let row ← d.positions.find? fun row => row.1 == pc
  pure row.2

theorem entry_present (d : Descriptor) : entry (some d) = some d.entry := rfl

theorem name_values (d : Descriptor) :
    name (some d) = d.name ∧ name none = "" := ⟨rfl, rfl⟩

theorem fileLine_first (d : Descriptor) (pc : Nat) (file : String) (line : Nat)
    (tail : List (Nat × String × Nat)) (h : d.positions = (pc, file, line) :: tail) :
    fileLine (some d) pc = some (file, line) := by
  simp [fileLine, h]

end GoLean.Runtime.FuncMetadata
