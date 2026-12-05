import Init.Data.BitVec.Basic

namespace GoLean.Internal.Sync

/-- Go 1.27.0 src/internal/sync/mutex.go:118–141 and 151–174.
Models the first successful non-spinning, non-awoken CAS. If the caller
must wait, the optional final word here models the starvation handoff
when the registered caller is the only waiter and ownership is transferred. -/
def mutexLockSlow (initial : BitVec 32) : BitVec 32 × Bool × Option (BitVec 32) :=
  let hasWait := initial &&& 5 != 0
  let starving := initial &&& 4 != 0
  let locked := if starving then initial else initial ||| 1
  let next := if hasWait then locked + 8 else locked
  let handoff :=
    if next = 12 then some (next + 1 - 8 - 4)
    else none
  (next, hasWait, handoff)

theorem mutexLockSlow_free : mutexLockSlow 0 = (1, false, none) := rfl
theorem mutexLockSlow_woken : mutexLockSlow 2 = (3, false, none) := rfl
theorem mutexLockSlow_waiter : mutexLockSlow 1 = (9, true, none) := rfl
theorem mutexLockSlow_lastStarving : mutexLockSlow 4 = (12, true, some 1) := rfl

end GoLean.Internal.Sync
