import GoLean.Encoding.Gob.IsExported

namespace GoLean.Encoding.Gob

inductive FieldBaseKind where
  | channel
  | function
  | other
  deriving DecidableEq

inductive FieldTypeView where
  | base (kind : FieldBaseKind)
  | pointer (element : FieldTypeView)

def fieldBaseKind : FieldTypeView → FieldBaseKind
  | .base kind => kind
  | .pointer element => fieldBaseKind element

/-- Go 1.27.0 encoding/gob/type.go:580–595. A missing result
    denotes a panic. The type view describes finite pointer chains. -/
def gobIsSent (field : Option (List Nat × Option FieldTypeView)) : Option Bool := do
  let (name, view) ← field
  if !gobIsExported name then
    return false
  let typ ← view
  return fieldBaseKind typ == .other

theorem gobIsSent_valid (name : List Nat) (typ : FieldTypeView) :
    gobIsSent (some (name, some typ)) = some true ↔
      gobIsExported name = true ∧
        fieldBaseKind typ ≠ .channel ∧ fieldBaseKind typ ≠ .function := by
  cases h : gobIsExported name <;> cases k : fieldBaseKind typ <;> simp [gobIsSent, h, k]

theorem gobIsSent_pointer (name : List Nat) (typ : FieldTypeView) :
    gobIsSent (some (name, some (.pointer typ))) = gobIsSent (some (name, some typ)) := rfl

theorem gobIsSent_base (name : List Nat) (kind : FieldBaseKind) :
    gobIsSent (some (name, some (.base kind))) =
      some (gobIsExported name && decide (kind ≠ .channel ∧ kind ≠ .function)) := by
  cases h : gobIsExported name <;> cases kind <;> simp [gobIsSent, fieldBaseKind, h]

theorem gobIsSent_missingType (name : List Nat) :
    gobIsSent (some (name, none)) = if gobIsExported name then none else some false := by
  cases h : gobIsExported name <;> simp [gobIsSent, h]

theorem gobIsSent_missingField : gobIsSent none = none := rfl

end GoLean.Encoding.Gob
