namespace GoLean.Time

-- Go 1.27.0 src/time/sys_unix.go:27–65 and
-- src/time/zoneinfo_read.go:575–599. State is a regular read-only file
-- without concurrent mutation. A descriptor is represented by its position.
inductive ZoneFileError where
  | absent | badDescriptor | badOffset | shortRead | tooLarge
  deriving DecidableEq

def openZoneFile (present : Bool) : Except ZoneFileError Nat :=
  if present then .ok 0 else .error .absent

def readZoneFile (size : Nat) (position : Option Nat) (requested : Nat) :
    Except ZoneFileError (Nat × Nat) :=
  match position with
  | none => .error .badDescriptor
  | some offset =>
    let read := min requested (size - offset)
    .ok (read, offset + read)

def closeZoneFile (_position : Option Nat) : Option Nat := none

def preadn (size : Nat) (position : Option Nat) (off : Int) (requested : Nat) :
    Option Nat × Nat × Option ZoneFileError :=
  if position.isNone then (none, 0, some .badDescriptor)
  else
    let target := if off < 0 then Int.ofNat size + off else off
    if target < 0 then (position, 0, some .badOffset)
    else
      let offset := target.toNat
      let available := min requested (size - offset)
      (some (offset + available), available,
        if available == requested then none else some .shortRead)

def readFile (present : Bool) (size : Nat) : Except ZoneFileError (Option Nat) :=
  if !present then .error .absent
  else if size > 10 * 2 ^ 20 then .error .tooLarge
  else .ok (if size == 0 then none else some size)

theorem openZoneFile_absent : openZoneFile false = .error .absent := rfl

theorem readZoneFile_afterEnd (size offset requested : Nat) (past : size ≤ offset) :
    readZoneFile size (some offset) requested = .ok (0, offset) := by
  simp [readZoneFile, Nat.sub_eq_zero_of_le past]

theorem closeZoneFile_discards (position : Option Nat) : closeZoneFile position = none := rfl

theorem preadn_seekEnd (size : Nat) :
    preadn (size + 1) (some 0) (-1) 1 = (some (size + 1), 1, none) := by
  have target : (size : Int) + 1 + (-1) = (size : Int) := by omega
  simp [preadn, target]

theorem readFile_limit : readFile true 10485760 = .ok (some 10485760) ∧
    readFile true 10485761 = .error .tooLarge := ⟨rfl, rfl⟩

end GoLean.Time
