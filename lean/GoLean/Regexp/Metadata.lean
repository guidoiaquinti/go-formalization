import Init

namespace GoLean.Regexp

structure Metadata where
  captures : Nat
  names : Option (List Nat)
  nameCapacity : Nat
  prefixID : Nat
  complete : Bool
  longest : Bool

/-- Go 1.27.0 src/regexp/regexp.go:114–117. Copy the stored fields.
Go identity and shallow reference sharing are checked by the driver. -/
def regexpCopy (m : Option Metadata) : Except Unit Metadata :=
  match m with
  | none => .error ()
  | some state => .ok state

theorem regexpCopy_preserves (m : Metadata) : regexpCopy (some m) = .ok m := rfl

/-- Go 1.27.0 src/regexp/regexp.go:162–164. Set the selection flag. -/
def regexpLongest (m : Option Metadata) : Except Unit Metadata := do
  let state ← regexpCopy m
  return {state with longest := true}

theorem regexpLongest_sets (m : Metadata) :
    regexpLongest (some m) = .ok {m with longest := true} := rfl

/-- Go 1.27.0 src/regexp/regexp.go:336–338. Return the stored count. -/
def regexpNumSubexp (m : Option Metadata) : Except Unit Nat :=
  (regexpCopy m).map Metadata.captures

theorem regexpNumSubexp_stored (m : Metadata) : regexpNumSubexp (some m) = .ok m.captures := rfl

/-- Go 1.27.0 src/regexp/regexp.go:345–347. Return the stored nil-or-slice
view, preserving names and capacity. -/
def regexpSubexpNames (m : Option Metadata) : Except Unit (Option (List Nat) × Nat) :=
  (regexpCopy m).map fun s => (s.names, s.nameCapacity)

theorem regexpSubexpNames_stored (m : Metadata) :
    regexpSubexpNames (some m) = .ok (m.names, m.nameCapacity) := rfl

/-- Go 1.27.0 src/regexp/regexp.go:356–365. Return the first matching
nonempty name. Token zero denotes the empty query. -/
def regexpSubexpIndex (m : Option Metadata) (name : Nat) : Except Unit Int :=
  if name = 0 then .ok (-1)
  else
    (regexpCopy m).map fun s =>
      (((s.names.getD []).findIdx? (· == name)).map Int.ofNat).getD (-1)

theorem regexpSubexpIndex_empty (m : Option Metadata) : regexpSubexpIndex m 0 = .ok (-1) := rfl

/-- Go 1.27.0 src/regexp/regexp.go:493–495. Return the stored prefix and
completeness bit. Each prefix token identifies an exact Go string. -/
def regexpLiteralPrefix (m : Option Metadata) : Except Unit (Nat × Bool) :=
  (regexpCopy m).map fun s => (s.prefixID, s.complete)

theorem regexpLiteralPrefix_stored (m : Metadata) :
    regexpLiteralPrefix (some m) = .ok (m.prefixID, m.complete) := rfl

end GoLean.Regexp
