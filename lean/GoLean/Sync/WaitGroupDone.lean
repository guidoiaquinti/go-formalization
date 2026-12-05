namespace GoLean.Sync

inductive WaitGroupDoneResult where
  | panicNil
  | panicNegative (count : Int) (waiters : Nat)
  | done (count : Int) (waiters released : Nat)

/-- Go 1.27.0 src/sync/waitgroup.go:155–157 and the negative-delta path
of Add at lines 104–145, for nonnegative counters outside a synctest
bubble with no concurrent mutations. -/
def waitGroupDone (counter : Option Nat) (waiters : Nat) : WaitGroupDoneResult :=
  match counter with
  | none => .panicNil
  | some count =>
    let next := (count : Int) - 1
    if next < 0 then .panicNegative next waiters
    else if next > 0 ∨ waiters = 0 then .done next waiters 0
    else .done next 0 waiters

theorem waitGroupDone_nil (waiters : Nat) : waitGroupDone none waiters = .panicNil := rfl

theorem waitGroupDone_zero (waiters : Nat) :
    waitGroupDone (some 0) waiters = .panicNegative (-1) waiters := by
  simp [waitGroupDone]

theorem waitGroupDone_last (waiters : Nat) :
    waitGroupDone (some 1) waiters = .done 0 0 waiters := by
  by_cases empty : waiters = 0
  · subst waiters
    simp [waitGroupDone]
  · simp [waitGroupDone, empty]

theorem waitGroupDone_nonfinal (counter waiters : Nat) (multiple : counter > 1) :
    waitGroupDone (some counter) waiters = .done ((counter : Int) - 1) waiters 0 := by
  have nonnegative : ¬ (counter : Int) - 1 < 0 := by omega
  have positive : 1 < (counter : Int) := by omega
  simp [waitGroupDone, nonnegative, positive]

end GoLean.Sync
