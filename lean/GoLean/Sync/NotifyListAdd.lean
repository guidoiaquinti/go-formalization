import Init.Data.BitVec.Lemmas

namespace GoLean.Sync

/-- Go 1.27.0 sync/runtime.go:40 and runtime/sema.go:578–582.
The atomic add returns the incremented counter. The helper subtracts one
from that result to obtain the ticket. -/
def notifyListAdd (wait : BitVec 32) : BitVec 32 × BitVec 32 :=
  let next := wait + 1
  (next - 1, next)

theorem notifyListAdd_ticket (wait : BitVec 32) :
    notifyListAdd wait = (wait, wait + 1) := by
  simp [notifyListAdd, BitVec.add_sub_cancel]

theorem notifyListAdd_wrap : notifyListAdd 0xffffffff = (0xffffffff, 0) := rfl

end GoLean.Sync
