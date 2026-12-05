namespace GoLean.Sync

/-- Go 1.27.0 sync/cond.go:101–109. None denotes a nil checker.
The snapshot after a failed CAS is supplied separately. -/
def copyCheckerCheck (self : Option Nat) (first last : Nat) (casOK : Bool) :
    Except String Nat :=
  match self with
  | none => .error "nil receiver"
  | some address =>
    if first == address || casOK || last == address then .ok address
    else .error "sync.Cond is copied"

theorem copyCheckerCheck_same (address last : Nat) (casOK : Bool) :
    copyCheckerCheck (some address) address last casOK = .ok address := by
  simp [copyCheckerCheck]

theorem copyCheckerCheck_recheck (address first : Nat) :
    copyCheckerCheck (some address) first address false = .ok address := by
  simp [copyCheckerCheck]

theorem copyCheckerCheck_copy (address saved : Nat) (h : saved ≠ address) :
    copyCheckerCheck (some address) saved saved false = .error "sync.Cond is copied" := by
  simp [copyCheckerCheck, h]

end GoLean.Sync
