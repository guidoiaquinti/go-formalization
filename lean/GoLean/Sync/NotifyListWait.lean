import Std.Tactic.BVDecide

namespace GoLean.Sync

/-- Go 1.27.0 sync/runtime.go:43 and runtime/sema.go:569–571,588–598.
The signed difference determines whether waiting can return without enqueueing. -/
def notifyListWait (ticket notified : BitVec 32) : Bool :=
  (ticket - notified).msb

theorem notifyListWait_previous (ticket : BitVec 32) :
    notifyListWait ticket (ticket + 1) = true := by
  have h : ticket - (ticket + 1) = -1 := by
    rw [BitVec.sub_eq_iff_eq_add, BitVec.add_comm ticket 1, ← BitVec.add_assoc]
    have cancel : (-1 : BitVec 32) + 1 = 0 := by decide
    rw [cancel]
    exact (BitVec.zero_add ticket).symm
  rw [notifyListWait, h]
  decide

theorem notifyListWait_equal (ticket : BitVec 32) :
    notifyListWait ticket ticket = false := by
  simp [notifyListWait]

end GoLean.Sync
