import Init.Data.BitVec.Basic

namespace GoLean.Internal.Sync

/-- Go 1.27.0 internal/sync/mutex.go:76–93.
The observed word precedes the CAS, whose comparison uses the current word. -/
def mutexTryLock (observed current : BitVec 32) : Bool × BitVec 32 :=
  if observed &&& 5 != 0 then (false, current)
  else if observed == current then (true, observed ||| 1)
  else (false, current)

theorem mutexTryLock_stable (state : BitVec 32) :
    mutexTryLock state state =
      (if state &&& 5 = 0 then (true, state ||| 1) else (false, state)) := by
  simp [mutexTryLock] <;> split <;> simp_all

theorem mutexTryLock_changed (observed current : BitVec 32) (h : observed ≠ current) :
    mutexTryLock observed current = (false, current) := by
  simp [mutexTryLock, h]

end GoLean.Internal.Sync
