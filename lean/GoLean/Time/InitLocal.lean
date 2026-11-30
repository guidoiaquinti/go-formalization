namespace GoLean.Time

-- Go 1.27.0 src/time/zoneinfo_unix.go:28–69.
-- Backend outcomes supply a location's epoch offset.
structure LocalZoneState where
  name : List Nat
  epochOffset : Int

private def text (s : String) : List Nat := s.toList.map Char.toNat

def initLocal (tz : Option (List Nat)) (loaded : Option Int) (prior : LocalZoneState) : LocalZoneState :=
  let fallback := { prior with name := text "UTC" }
  match tz with
  | none =>
    match loaded with
    | some offset => ⟨text "Local", offset⟩
    | none => fallback
  | some name =>
    let name := if name.head? == some 58 then name.drop 1 else name
    if name.isEmpty || name == text "UTC" then fallback
    else match loaded with
      | none => fallback
      | some offset => ⟨if name == text "/etc/localtime" then text "Local" else name, offset⟩

theorem initLocal_unset (offset : Int) (prior : LocalZoneState) :
    initLocal none (some offset) prior = ⟨text "Local", offset⟩ := rfl

theorem initLocal_empty (loaded : Option Int) (prior : LocalZoneState) :
    initLocal (some []) loaded prior = { prior with name := text "UTC" } := rfl

theorem initLocal_colonLocaltime (offset : Int) (prior : LocalZoneState) :
    initLocal (some (text ":/etc/localtime")) (some offset) prior = ⟨text "Local", offset⟩ := rfl

end GoLean.Time
