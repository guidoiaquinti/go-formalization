import GoLean.Go.Types.OperandMode

namespace GoLean.Go.Types.OperandIsNil

open GoLean.Go.Types.OperandMode (Mode mode)

/-- Only identity with the canonical untyped-nil descriptor is observable
through the Go interface comparison. -/
structure Operand where
  stored : Mode
  canonicalUntypedNil : Bool

/-- Go 1.27.0, go/types/operand.go:314–320, using the go/types branch. -/
def isNil (receiver : Option Operand) : Except Unit Bool := do
  let stored ← mode (receiver.map Operand.stored)
  return stored == 7 && (receiver.map Operand.canonicalUntypedNil).getD false

theorem nilReceiver : isNil none = .error () := rfl

theorem exactIdentity (stored : Mode) (canonical : Bool) :
    isNil (some ⟨stored, canonical⟩) =
      .ok (decide (stored.toNat = 7 ∧ canonical = true)) := by
  change Except.ok ((stored == 7) && canonical) = _
  by_cases h : stored.toNat = 7
  · have eq : stored = 7#8 := BitVec.eq_of_toNat_eq h
    subst stored
    cases canonical <;> rfl
  · have ne : stored ≠ 7#8 := fun eq => h (congrArg BitVec.toNat eq)
    have unequal : (stored == 7#8) = false := beq_eq_false_iff_ne.mpr ne
    simp [unequal, h]

end GoLean.Go.Types.OperandIsNil
