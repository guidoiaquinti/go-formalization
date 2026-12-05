namespace GoLean.Sync

/-- Go 1.27.0 src/sync/poolqueue.go:80–108. The slot occupancy is the
observation at the masked head index. Tag 0 is nil and tag 1 is its sentinel. -/
def poolDequeuePushHead (head tail capacity : Nat) (occupied : Bool) (value : Nat) :
    Option (Nat × Nat × Nat) :=
  if (tail + capacity) % 2^32 = head then none
  else if occupied then none
  else some ((head + 1) % 2^32, head &&& (capacity - 1), if value = 0 then 1 else value)

theorem poolDequeuePushHead_success (head tail capacity value : Nat)
    (room : (tail + capacity) % 2^32 ≠ head) :
    poolDequeuePushHead head tail capacity false value =
      some ((head + 1) % 2^32, head &&& (capacity - 1), if value = 0 then 1 else value) := by
  simp [poolDequeuePushHead, room]

theorem poolDequeuePushHead_full (head tail capacity value : Nat) (occupied : Bool)
    (full : (tail + capacity) % 2^32 = head) :
    poolDequeuePushHead head tail capacity occupied value = none := by
  simp [poolDequeuePushHead, full]

theorem poolDequeuePushHead_occupied (head tail capacity value : Nat) :
    poolDequeuePushHead head tail capacity true value = none := by
  by_cases full : (tail + capacity) % 2^32 = head <;> simp [poolDequeuePushHead, full]

end GoLean.Sync
