namespace GoLean.Sync

/-- Go 1.27.0 src/sync/rwmutex.go:114–127, with race instrumentation disabled.
A missing receiver panics. The flag denotes a call to rUnlockSlow. -/
def rwMutexRUnlock (readerCount : Option Int) : Option (Int × Bool) :=
  readerCount.map fun count =>
    let next := if count = -2147483648 then 2147483647 else count - 1
    (next, decide (next < 0))

theorem rwMutexRUnlock_nil : rwMutexRUnlock none = none := rfl

theorem rwMutexRUnlock_count (count : Int) (lower : -2147483648 ≤ count)
    (upper : count ≤ 2147483647) :
    (rwMutexRUnlock (some count)).map Prod.fst =
      some ((count - 1 + 2147483648) % 4294967296 - 2147483648) := by
  by_cases atLimit : count = -2147483648
  · subst count
    decide
  · simp [rwMutexRUnlock, atLimit]
    omega

theorem rwMutexRUnlock_slow (count : Int) :
    (rwMutexRUnlock (some count)).map Prod.snd =
      some (decide (count ≤ 0 ∧ count ≠ -2147483648)) := by
  by_cases atLimit : count = -2147483648
  · subst count
    decide
  · simp [rwMutexRUnlock, atLimit]
    omega

end GoLean.Sync
