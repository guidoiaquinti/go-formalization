import Init.Data.BitVec.Basic

namespace GoLean.Internal.Sync

inductive MutexLockRoute where
  | panicNil
  | acquired (state : BitVec 32)
  | slow (state : BitVec 32)

/-- Go 1.27.0 src/internal/sync/mutex.go:61–72. The state is the word
at the initial CAS. The result stops at the delegation to lockSlow. -/
def mutexLock (state : Option (BitVec 32)) : MutexLockRoute :=
  match state with
  | none => .panicNil
  | some word =>
    if word = 0 then .acquired 1 else .slow word

theorem mutexLock_nil : mutexLock none = .panicNil := rfl

theorem mutexLock_empty : mutexLock (some 0) = .acquired 1 := rfl

theorem mutexLock_nonzero (word : BitVec 32) (nonzero : word ≠ 0) :
    mutexLock (some word) = .slow word := by
  change (if word = 0 then MutexLockRoute.acquired 1 else MutexLockRoute.slow word) = _
  split
  next zero => exact False.elim (nonzero zero)
  next => rfl

end GoLean.Internal.Sync
