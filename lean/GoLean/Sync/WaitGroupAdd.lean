namespace GoLean.Sync

inductive WaitGroupAddResult where
  | panicNil
  | panicNegative (count : Int) (waiters : Nat)
  | panicMisuse (count : Int) (waiters : Nat)
  | done (count : Int) (waiters released : Nat)

private def signedWord (value : Int) : Int :=
  (value + 2147483648) % 4294967296 - 2147483648

/-- Go 1.27.0 src/sync/waitgroup.go:77–146, outside synctest and
without concurrent state changes or race instrumentation. The count is the
signed high word; the waiter count occupies the low 31 bits. -/
def waitGroupAdd (counter : Option Int) (waiters : Nat) (delta : Int) : WaitGroupAddResult :=
  match counter with
  | none => .panicNil
  | some count =>
    let next := signedWord (count + delta)
    if next < 0 then .panicNegative next waiters
    else if waiters ≠ 0 ∧ delta > 0 ∧ next = signedWord delta then .panicMisuse next waiters
    else if next > 0 ∨ waiters = 0 then .done next waiters 0
    else .done next 0 waiters

theorem waitGroupAdd_negative (count delta : Int) (waiters : Nat)
    (negative : signedWord (count + delta) < 0) :
    waitGroupAdd (some count) waiters delta =
      .panicNegative (signedWord (count + delta)) waiters := by
  simp [waitGroupAdd, negative]

theorem waitGroupAdd_firstWithWaiters (waiters : Nat) (present : waiters ≠ 0)
    (delta : Int) (positive : 0 < delta) (nonnegative : 0 ≤ signedWord delta) :
    waitGroupAdd (some 0) waiters delta = .panicMisuse (signedWord delta) waiters := by
  simp [waitGroupAdd, present, positive, Int.not_lt.mpr nonnegative]

theorem waitGroupAdd_last (count waiters : Nat) :
    waitGroupAdd (some (count : Int)) waiters (-(count : Int)) = .done 0 0 waiters := by
  have zero : signedWord ((count : Int) + -(count : Int)) = 0 := by
    unfold signedWord
    omega
  by_cases empty : waiters = 0
  · subst waiters
    simp [waitGroupAdd, zero]
  · have notNegative : ¬ (count : Int) < 0 := by omega
    simp [waitGroupAdd, zero, empty, notNegative]

end GoLean.Sync
