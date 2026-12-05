namespace GoLean.Sync

structure RWLockState where
  writerHeld : Bool
  readerCount : Int

/-- Go 1.27.0 sync/rwmutex.go:169–197.
The writer mutex is tried first. If readers are present, release it again.
The reader count uses Go's negative sentinel while write-locked. -/
def rwMutexTryLock (state : RWLockState) : Bool × RWLockState :=
  if state.writerHeld then (false, state)
  else if state.readerCount = 0 then (true, ⟨true, -(2 ^ 30)⟩)
  else (false, state)

theorem rwMutexTryLock_free :
    rwMutexTryLock ⟨false, 0⟩ = (true, ⟨true, -(2 ^ 30)⟩) := rfl

theorem rwMutexTryLock_readers (count : Int) (h : count ≠ 0) :
    rwMutexTryLock ⟨false, count⟩ = (false, ⟨false, count⟩) := by
  simp [rwMutexTryLock, h]

theorem rwMutexTryLock_writer (count : Int) :
    rwMutexTryLock ⟨true, count⟩ = (false, ⟨true, count⟩) := rfl

/-- Go 1.27.0 sync/rwmutex.go:87–108.
With a stable reader count below the signed limit, the first CAS succeeds. -/
def rwMutexTryRLock (state : RWLockState) : Bool × RWLockState :=
  if state.readerCount < 0 then (false, state)
  else (true, { state with readerCount := state.readerCount + 1 })

theorem rwMutexTryRLock_negative (state : RWLockState) (h : state.readerCount < 0) :
    rwMutexTryRLock state = (false, state) := by
  simp [rwMutexTryRLock, h]

theorem rwMutexTryRLock_nonnegative (state : RWLockState) (h : ¬ state.readerCount < 0) :
    rwMutexTryRLock state = (true, { state with readerCount := state.readerCount + 1 }) := by
  simp [rwMutexTryRLock, h]

end GoLean.Sync
