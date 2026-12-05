namespace GoLean.Sync

inductive PoolChainPushRoute where
  | initialize (capacity : Nat)
  | reuse (capacity : Nat)
  | grow (capacity : Nat)

/-- Go 1.27.0 src/sync/poolqueue.go:220–249. A present capacity means
there is an existing head. The Boolean gives whether its push succeeds.
A freshly allocated dequeue always has room for the first push. -/
def poolChainPushHead (capacity : Option Nat) (accepted : Bool) : PoolChainPushRoute :=
  match capacity with
  | none => .initialize 8
  | some size =>
    if accepted then .reuse size else .grow (min (size * 2) (2^30))

theorem poolChainPushHead_initialize (accepted : Bool) :
    poolChainPushHead none accepted = .initialize 8 := rfl

theorem poolChainPushHead_reuse (size : Nat) :
    poolChainPushHead (some size) true = .reuse size := rfl

theorem poolChainPushHead_double (size : Nat) (fits : size * 2 ≤ 2^30) :
    poolChainPushHead (some size) false = .grow (size * 2) := by
  simp [poolChainPushHead, Nat.min_eq_left fits]

theorem poolChainPushHead_cap (size : Nat) (limit : 2^30 ≤ size * 2) :
    poolChainPushHead (some size) false = .grow (2^30) := by
  simp [poolChainPushHead, Nat.min_eq_right limit]

end GoLean.Sync
