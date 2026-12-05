namespace GoLean.Sync

inductive RWMutexUnlockResult where
  | panicNil
  | fatalUnlocked (count : Int)
  | released (count : Int) (readerPermits : Nat)
  deriving DecidableEq

/-- Go 1.27.0 src/sync/rwmutex.go:201–224 with race instrumentation disabled.
A released result records the post-add count and the number of reader
semaphore releases before unlocking the internal writer mutex. -/
def rwMutexUnlock (readerCount : Option Int) : RWMutexUnlockResult :=
  match readerCount with
  | none => .panicNil
  | some count =>
    let next := (count + 1073741824 + 2147483648) % 4294967296 - 2147483648
    if next ≥ 1073741824 then .fatalUnlocked next
    else .released next next.toNat

theorem rwMutexUnlock_nil : rwMutexUnlock none = .panicNil := rfl

theorem rwMutexUnlock_writer (waiters : Nat) (bounded : waiters < 1073741824) :
    rwMutexUnlock (some ((waiters : Int) - 1073741824)) =
      .released (waiters : Int) waiters := by
  have count : ((waiters : Int) - 1073741824 + 1073741824 + 2147483648) %
      4294967296 - 2147483648 = waiters := by omega
  have below : ¬ (waiters : Int) ≥ 1073741824 := by omega
  unfold rwMutexUnlock
  dsimp only
  rw [count]
  simp [below]

theorem rwMutexUnlock_unlocked (readers : Nat) (bounded : readers < 1073741824) :
    rwMutexUnlock (some (readers : Int)) =
      .fatalUnlocked ((readers : Int) + 1073741824) := by
  have count : ((readers : Int) + 1073741824 + 2147483648) %
      4294967296 - 2147483648 = (readers : Int) + 1073741824 := by omega
  have above : (readers : Int) + 1073741824 ≥ 1073741824 := by omega
  simp [rwMutexUnlock, count, above]

end GoLean.Sync
