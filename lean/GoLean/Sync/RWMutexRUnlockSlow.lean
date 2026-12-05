namespace GoLean.Sync

inductive RUnlockSlowResult where
  | fatalUnlocked
  | updated (waiters : Int) (released : Bool)

/-- Go 1.27.0 src/sync/rwmutex.go:129–139, without race instrumentation.
Inputs represent signed int32 values. -/
def rwMutexRUnlockSlow (r waiters : Int) : RUnlockSlowResult :=
  let previous := if r = 2147483647 then -2147483648 else r + 1
  if previous = 0 ∨ previous = -1073741824 then .fatalUnlocked
  else
    let next := if waiters = -2147483648 then 2147483647 else waiters - 1
    .updated next (decide (next = 0))

theorem rwMutexRUnlockSlow_fatal (r waiters : Int)
    (invalid : r = -1 ∨ r = -1073741825) :
    rwMutexRUnlockSlow r waiters = .fatalUnlocked := by
  rcases invalid with h | h <;> subst r <;> simp [rwMutexRUnlockSlow]

theorem rwMutexRUnlockSlow_release (r waiters : Int)
    (nonfatal : r ≠ -1 ∧ r ≠ -1073741825) :
    ∃ next, rwMutexRUnlockSlow r waiters = .updated next (decide (waiters = 1)) := by
  have valid : ¬ ((if r = 2147483647 then -2147483648 else r + 1) = 0 ∨
      (if r = 2147483647 then -2147483648 else r + 1) = -1073741824) := by
    split <;> omega
  have release : ((if waiters = -2147483648 then 2147483647 else waiters - 1) = 0) ↔
      waiters = 1 := by
    split <;> omega
  simp [rwMutexRUnlockSlow, valid, release]

end GoLean.Sync
