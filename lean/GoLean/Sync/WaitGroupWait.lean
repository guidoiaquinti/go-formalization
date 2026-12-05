namespace GoLean.Sync

inductive WaitGroupWaitResult where
  | panicNil
  | immediate (waiters : Nat)
  | acquired (registeredWaiters : Nat) (panicReused : Bool)

/-- Go 1.27.0 src/sync/waitgroup.go:160–222. The count and waiters come
from the snapshot where the CAS succeeds, or from the load on a zero
counter. After acquisition, postWakeState is the word loaded by Wait.
This model assumes the waiter increment fits in the low 31 bits. -/
def waitGroupWait (counter : Option Nat) (waiters postWakeState : Nat) : WaitGroupWaitResult :=
  match counter with
  | none => .panicNil
  | some 0 => .immediate waiters
  | some (_ + 1) => .acquired (waiters + 1) (decide (postWakeState ≠ 0))

theorem waitGroupWait_nil (waiters state : Nat) :
    waitGroupWait none waiters state = .panicNil := rfl

theorem waitGroupWait_zero (waiters state : Nat) :
    waitGroupWait (some 0) waiters state = .immediate waiters := rfl

theorem waitGroupWait_reset (count waiters : Nat) :
    waitGroupWait (some (count + 1)) waiters 0 = .acquired (waiters + 1) false := rfl

theorem waitGroupWait_reuse (count waiters state : Nat) (nonzero : state ≠ 0) :
    waitGroupWait (some (count + 1)) waiters state = .acquired (waiters + 1) true := by
  simp [waitGroupWait, nonzero]

end GoLean.Sync
