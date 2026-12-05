namespace GoLean.Sync

inductive CondWaitStep where
  | check | register | unlock | wait | relock
  deriving Repr

/-- Go 1.27.0 sync/cond.go:67–73. The runtime wait is assumed to return
after notification. Locker failures stop the call at the failing operation. -/
def condWait (checkerOK unlockOK lockOK : Bool) : List CondWaitStep × Bool :=
  if !checkerOK then ([.check], false)
  else if !unlockOK then ([.check, .register, .unlock], false)
  else ([.check, .register, .unlock, .wait, .relock], lockOK)

theorem condWait_order :
    condWait true true true = ([.check, .register, .unlock, .wait, .relock], true) := rfl

theorem condWait_unlockFailure (lockOK : Bool) :
    condWait true false lockOK = ([.check, .register, .unlock], false) := rfl

theorem condWait_rejected (unlockOK lockOK : Bool) :
    condWait false unlockOK lockOK = ([.check], false) := rfl

end GoLean.Sync
