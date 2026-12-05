namespace GoLean.Sync

/-- Go 1.27.0 sync/cond.go:82–85. The checker runs before notification.
The count abstracts outstanding tickets, including registered but unparked waiters. -/
def condSignal (checkerOK : Bool) (pending : Nat) : Nat × Except Unit Unit :=
  if checkerOK then (pending - 1, .ok ()) else (pending, .error ())

theorem condSignal_empty : condSignal true 0 = (0, .ok ()) := rfl
theorem condSignal_one (remaining : Nat) :
    condSignal true (remaining + 1) = (remaining, .ok ()) := rfl
theorem condSignal_rejected (pending : Nat) :
    condSignal false pending = (pending, .error ()) := rfl

/-- Go 1.27.0 sync/cond.go:93–96. Broadcast notifies every pending ticket. -/
def condBroadcast (checkerOK : Bool) (pending : Nat) : Nat × Except Unit Unit :=
  if checkerOK then (0, .ok ()) else (pending, .error ())

theorem condBroadcast_all (pending : Nat) :
    condBroadcast true pending = (0, .ok ()) := rfl

theorem condBroadcast_rejected (pending : Nat) :
    condBroadcast false pending = (pending, .error ()) := rfl

end GoLean.Sync
