namespace GoLean.Sync

/-- Go 1.27.0 src/sync/poolqueue.go:112–143, for an uncontended pop.
The optional result distinguishes an empty queue from a successful nil pop.
A successful result identifies the slot to clear. Stored tag 1 is the nil sentinel. -/
def poolDequeuePopHead (head tail capacity stored : Nat) : Option (Nat × Nat × Nat) :=
  if head = tail then none
  else
    let next := (head + (2^32 - 1)) % 2^32
    some (next, next &&& (capacity - 1), if stored = 1 then 0 else stored)

theorem poolDequeuePopHead_empty (head capacity stored : Nat) :
    poolDequeuePopHead head head capacity stored = none := by
  simp [poolDequeuePopHead]

theorem poolDequeuePopHead_nonempty (head tail capacity stored : Nat)
    (nonempty : head ≠ tail) :
    poolDequeuePopHead head tail capacity stored =
      some ((head + (2^32 - 1)) % 2^32,
        ((head + (2^32 - 1)) % 2^32) &&& (capacity - 1),
        if stored = 1 then 0 else stored) := by
  simp [poolDequeuePopHead, nonempty]

/-- Go 1.27.0 src/sync/poolqueue.go:147–184, for an uncontended pop.
The optional result gives the next tail, the old tail slot to clear,
and the decoded payload. Stored tag 1 is the nil sentinel. -/
def poolDequeuePopTail (head tail capacity stored : Nat) : Option (Nat × Nat × Nat) :=
  if head = tail then none
  else some ((tail + 1) % 2^32, tail &&& (capacity - 1), if stored = 1 then 0 else stored)

theorem poolDequeuePopTail_empty (tail capacity stored : Nat) :
    poolDequeuePopTail tail tail capacity stored = none := by
  simp [poolDequeuePopTail]

theorem poolDequeuePopTail_nonempty (head tail capacity stored : Nat)
    (nonempty : head ≠ tail) :
    poolDequeuePopTail head tail capacity stored =
      some ((tail + 1) % 2^32, tail &&& (capacity - 1), if stored = 1 then 0 else stored) := by
  simp [poolDequeuePopTail, nonempty]

end GoLean.Sync
