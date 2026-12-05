namespace GoLean.Database.Sql.Driver

inductive ValueKind where
  | nilInterface | bytes | boolean | float64 | int64 | string | time | decimal | other

def isValue : ValueKind → Bool
  | .other => false
  | _ => true

def isScanValue (kind : ValueKind) : Bool := isValue kind

theorem isValue_spec (kind : ValueKind) :
    isValue kind = false ↔ kind = .other := by cases kind <;> simp [isValue]

theorem isScanValue_spec (kind : ValueKind) :
    isScanValue kind = isValue kind := rfl

end GoLean.Database.Sql.Driver
