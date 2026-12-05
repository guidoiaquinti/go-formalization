import GoLean.Container.Ring.Neighbors

namespace GoLean.Container.Ring

/-- Go 1.27.0, src/container/ring/ring.go:18–22. -/
def ringInit (receiver : Nat) : Option NeighborNode → NeighborOutcome
  | none => .panic
  | some node => .returned (some receiver) ⟨some receiver, some receiver, node.payload⟩

/-- Each iteration creates one fresh node and its backward link. Closing the
chain sets the last node's forward link and the root's backward link.
Go 1.27.0, src/container/ring/ring.go:60–74. -/
structure NewRing where
  tailLength : Nat
  deriving DecidableEq

def NewRing.size (r : NewRing) : Nat := r.tailLength + 1

def NewRing.node (r : NewRing) (i : Nat) : NeighborNode :=
  ⟨some (if i == r.tailLength then 0 else i + 1),
    some (if i == 0 then r.tailLength else i - 1), false⟩

def ringNew (n : Int) : Option NewRing :=
  if n ≤ 0 then none else some ⟨n.toNat - 1⟩

inductive MoveInput where
  | absent
  | unlinked
  | linked (size position : Nat)

inductive MoveOutcome where
  | panic
  | returned (position : Nat) (initialized : Bool)

private def walk (size stride : Nat) : Nat → Nat → Nat
  | 0, pos => pos
  | steps + 1, pos => walk size stride steps ((pos + stride) % size)

/-- Go 1.27.0, src/container/ring/ring.go:42–56. A rooted valid ring has
its distinct node identities numbered in cyclic forward order. -/
def ringMove (n : Int) : MoveInput → MoveOutcome
  | .absent => .panic
  | .unlinked => .returned 0 true
  | .linked size position =>
    let stride := if n < 0 then size - 1 else 1
    .returned (walk size stride n.natAbs position) false

theorem ringInit_nil (r : Nat) : ringInit r none = .panic := rfl

theorem ringInit_self (r : Nat) (node : NeighborNode) :
    ringInit r (some node) = .returned (some r) ⟨some r, some r, node.payload⟩ := rfl

theorem ringNew_nonpositive (n : Int) (h : n ≤ 0) : ringNew n = none := by
  simp [ringNew, h]

theorem ringNew_positive (n : Nat) (h : 0 < n) :
    ∃ r, ringNew (n : Int) = some r ∧ r.size = n ∧
      ∀ i, i < n →
        r.node i = ⟨some ((i + 1) % n), some ((i + n - 1) % n), false⟩ := by
  refine ⟨⟨n - 1⟩, ?_, ?_, ?_⟩
  · simp [ringNew, Nat.ne_of_gt h]
  · simp [NewRing.size]
    omega
  · intro i hi
    simp only [NewRing.node, beq_iff_eq]
    have hn : n - 1 + 1 = n := by omega
    have hnext : (if i = n - 1 then 0 else i + 1) = (i + 1) % n := by
      split
      · rename_i heq
        rw [heq, hn, Nat.mod_self]
      · symm
        exact Nat.mod_eq_of_lt (by omega)
    have hprev : (if i = 0 then n - 1 else i - 1) = (i + n - 1) % n := by
      split
      · rename_i heq
        rw [heq, Nat.zero_add, Nat.mod_eq_of_lt (by omega)]
      · rw [show i + n - 1 = (i - 1) + n by omega, Nat.add_mod_right]
        symm
        exact Nat.mod_eq_of_lt (by omega)
    rw [hnext, hprev]

private theorem walk_eq (size stride steps pos : Nat) (hpos : pos < size) :
    walk size stride steps pos = (pos + steps * stride) % size := by
  induction steps generalizing pos with
  | zero => simp [walk, Nat.mod_eq_of_lt hpos]
  | succ steps ih =>
    have hsize : 0 < size := by omega
    rw [walk, ih ((pos + stride) % size) (Nat.mod_lt _ hsize)]
    rw [Nat.mod_add_mod, Nat.succ_mul]
    congr 1
    omega

theorem ringMove_nil (n : Int) : ringMove n .absent = .panic := rfl

theorem ringMove_unlinked (n : Int) : ringMove n .unlinked = .returned 0 true := rfl

theorem ringMove_linked (n : Int) (size position : Nat) (hpos : position < size) :
    ringMove n (.linked size position) =
      .returned ((position + n.natAbs * (if n < 0 then size - 1 else 1)) % size) false := by
  simpa only [ringMove] using congrArg (fun result => MoveOutcome.returned result false)
    (walk_eq size (if n < 0 then size - 1 else 1) n.natAbs position hpos)

end GoLean.Container.Ring
