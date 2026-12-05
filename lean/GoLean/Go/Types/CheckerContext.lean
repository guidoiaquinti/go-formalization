namespace GoLean.Go.Types.CheckerContext

structure CheckerState where
  context : Option Nat

structure Result where
  returned : Nat
  stored : CheckerState
  nextFresh : Nat

/-- Go 1.27.0, go/types/named.go:709–714. A fresh identity comes
from the caller's allocation supply and is installed on the checker. -/
def context (checker : Option CheckerState) (nextFresh : Nat) : Except Unit Result :=
  match checker with
  | none => .error ()
  | some ⟨some id⟩ => .ok ⟨id, ⟨some id⟩, nextFresh⟩
  | some ⟨none⟩ => .ok ⟨nextFresh, ⟨some nextFresh⟩, nextFresh + 1⟩

theorem nilReceiver (nextFresh : Nat) : context none nextFresh = .error () := rfl

theorem reuse (id nextFresh : Nat) :
    context (some ⟨some id⟩) nextFresh = .ok ⟨id, ⟨some id⟩, nextFresh⟩ := rfl

theorem allocate (nextFresh : Nat) :
    context (some ⟨none⟩) nextFresh = .ok ⟨nextFresh, ⟨some nextFresh⟩, nextFresh + 1⟩ := rfl

theorem reuseAfterAllocation (nextFresh : Nat) :
    (do
      let fresh ← context (some ⟨none⟩) nextFresh
      context (some fresh.stored) fresh.nextFresh) =
      .ok ⟨nextFresh, ⟨some nextFresh⟩, nextFresh + 1⟩ := rfl

end GoLean.Go.Types.CheckerContext
