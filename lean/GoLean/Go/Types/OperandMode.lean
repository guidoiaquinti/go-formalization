namespace GoLean.Go.Types.OperandMode

abbrev Mode := BitVec 8

/-- Go 1.27.0, go/types/operand.go:67–69. A present operand exposes its
stored mode byte. A typed nil receiver panics. -/
def mode : Option Mode → Except Unit Mode
  | none => .error ()
  | some stored => .ok stored

/-- Go 1.27.0, go/types/operand.go:75–77. Zero is the invalid sentinel. -/
def isValid (receiver : Option Mode) : Except Unit Bool := do
  let stored ← mode receiver
  return stored != 0

theorem mode_nil : mode none = .error () := rfl

theorem mode_stored (stored : Mode) : mode (some stored) = .ok stored := rfl

theorem isValid_nil : isValid none = .error () := rfl

theorem isValid_nonzero (stored : Mode) :
    isValid (some stored) = .ok (decide (stored.toNat ≠ 0)) := by
  change Except.ok (stored != 0) = Except.ok (decide (stored.toNat ≠ 0))
  by_cases zero : stored = 0
  · subst stored
    rfl
  · have nz : stored.toNat ≠ 0 := by
      intro impossible
      apply zero
      apply BitVec.eq_of_toNat_eq
      exact impossible
    simpa [nz] using zero

end GoLean.Go.Types.OperandMode
