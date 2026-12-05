namespace GoLean.Go.Types.IfacePairIdentical

structure Pair where
  left : Nat
  right : Nat
  previous : Option Nat

/-- Go 1.27.0, go/types/predicates.go:235–243. Compare the current
interface references in either orientation, ignoring the stack link.
Reference zero represents a nil interface pointer. An absent pair
differs from a present pair containing nil interface pointers. -/
def identical (left right : Option Pair) : Except Unit Bool :=
  match left, right with
  | some p, some q =>
    .ok ((p.left == q.left && p.right == q.right) ||
      (p.left == q.right && p.right == q.left))
  | _, _ => .error ()

theorem unordered_pair (left right : Pair) :
    identical (some left) (some right) = .ok true ↔
      (left.left = right.left ∧ left.right = right.right) ∨
      (left.left = right.right ∧ left.right = right.left) := by
  simp [identical]

theorem previous_irrelevant (x y u v : Nat) (p q p' q' : Option Nat) :
    identical (some ⟨x, y, p⟩) (some ⟨u, v, q⟩) =
      identical (some ⟨x, y, p'⟩) (some ⟨u, v, q'⟩) := rfl

theorem swap_right (left right : Pair) :
    identical (some left) (some ⟨right.right, right.left, right.previous⟩) =
      identical (some left) (some right) := by
  simp [identical, Bool.or_comm]

theorem nil_pairs (somePair : Option Pair) :
    identical none somePair = .error () ∧ identical somePair none = .error () := by
  cases somePair <;> exact ⟨rfl, rfl⟩

end GoLean.Go.Types.IfacePairIdentical
