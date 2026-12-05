namespace GoLean.Container.Ring

/-- A valid rooted ring, projected to the forward traversal until it reaches the root
again. Each tail entry represents a distinct non-root node. -/
inductive RingShape where
  | empty
  | uninitialized
  | linked (tail : List Unit)
  deriving DecidableEq

private def countUntilRoot (count : Nat) : List Unit → Nat
  | [] => count
  | () :: remaining => countUntilRoot (count + 1) remaining

/-- Source: Go 1.27.0 src/container/ring/ring.go:18–30, 114–125.
The lazy root initialization in Next precedes the loop. On initialized rings
the first step is Next and all further steps follow the stored next links. -/
def ringLen : RingShape → Nat × RingShape
  | .empty => (0, .empty)
  | .uninitialized => (1, .linked [])
  | .linked tail => (countUntilRoot 1 tail, .linked tail)

private theorem countUntilRoot_eq (tail : List Unit) (count : Nat) :
    countUntilRoot count tail = count + tail.length := by
  induction tail generalizing count with
  | nil => simp [countUntilRoot]
  | cons node remaining ih =>
    cases node
    simp only [countUntilRoot, List.length_cons, ih]
    omega

theorem ringLen_empty : ringLen .empty = (0, .empty) := rfl

theorem ringLen_uninitialized : ringLen .uninitialized = (1, .linked []) := rfl

theorem ringLen_linked (tail : List Unit) :
    ringLen (.linked tail) = (tail.length + 1, .linked tail) := by
  simp [ringLen, countUntilRoot_eq, Nat.add_comm]

end GoLean.Container.Ring
