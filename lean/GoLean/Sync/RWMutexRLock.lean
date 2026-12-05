namespace GoLean.Sync

/-- Go 1.27.0 src/sync/rwmutex.go:67–80, with race instrumentation disabled.
A missing receiver panics. The returned flag denotes a reader semaphore
acquisition, whose blocking and scheduling are external to this model. -/
def rwMutexRLock (readerCount : Option Int) : Option (Int × Bool) :=
  readerCount.map fun count =>
    let next := if count = 2147483647 then -2147483648 else count + 1
    (next, decide (next < 0))

theorem rwMutexRLock_nil : rwMutexRLock none = none := rfl

theorem rwMutexRLock_count (count : Int) (lower : -2147483648 ≤ count)
    (upper : count ≤ 2147483647) :
    (rwMutexRLock (some count)).map Prod.fst =
      some ((count + 1 + 2147483648) % 4294967296 - 2147483648) := by
  by_cases atLimit : count = 2147483647
  · subst count
    decide
  · simp [rwMutexRLock, atLimit]
    omega

theorem rwMutexRLock_semaphore (count : Int) :
    (rwMutexRLock (some count)).map Prod.snd =
      some (decide (count < -1 ∨ count = 2147483647)) := by
  by_cases atLimit : count = 2147483647
  · subst count
    decide
  · simp [rwMutexRLock, atLimit]
    omega

end GoLean.Sync
