import Init.Data.BitVec.Basic

namespace GoLean.Sync

/-- Go 1.27.0 sync/runtime.go:49 and runtime/sema.go:668–685.
Models the notification counter update when the wait count is stable. -/
def notifyListNotifyOne (wait notified : BitVec 32) : BitVec 32 :=
  if wait == notified then notified else notified + 1

theorem notifyListNotifyOne_empty (counter : BitVec 32) :
    notifyListNotifyOne counter counter = counter := by
  simp [notifyListNotifyOne]

theorem notifyListNotifyOne_pending (wait notified : BitVec 32) (h : wait ≠ notified) :
    notifyListNotifyOne wait notified = notified + 1 := by
  simp [notifyListNotifyOne, h]

/-- Go 1.27.0 sync/runtime.go:46 and runtime/sema.go, notifyListNotifyAll.
For stable counters the fast path leaves an already caught-up counter unchanged. -/
def notifyListNotifyAll (wait notified : BitVec 32) : BitVec 32 :=
  if wait == notified then notified else wait

theorem notifyListNotifyAll_catchesUp (wait notified : BitVec 32) :
    notifyListNotifyAll wait notified = wait := by
  by_cases h : wait = notified
  · subst notified
    simp [notifyListNotifyAll]
  · simp [notifyListNotifyAll, h]

end GoLean.Sync
