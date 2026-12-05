import GoLean.Container.Heap.Down

namespace GoLean.Container.Heap

inductive FixCall where
  | len
  | sift (call : Call)

private def comparisonCount (calls : List Call) : Nat :=
  calls.countP fun call => match call with
    | .less .. => true
    | .swap .. => false

/-- Execute the reply cursor for a completed callback trace. Swaps do not
request a reply, and each Less callback consumes the low reply bit. -/
def remainingReplies (decisions : Nat) : List Call → Nat
  | [] => decisions
  | .less _ _ :: rest => remainingReplies (decisions / 2) rest
  | .swap _ _ :: rest => remainingReplies decisions rest

private theorem counted_replies (decisions : Nat) (calls : List Call) :
    decisions / 2 ^ comparisonCount calls = remainingReplies decisions calls := by
  induction calls generalizing decisions with
  | nil => simp [comparisonCount, remainingReplies]
  | cons call rest ih =>
    cases call with
    | less a b =>
      rw [remainingReplies, ← ih]
      simp [comparisonCount, Nat.pow_succ, Nat.div_div_eq_div_mul, Nat.mul_comm]
    | swap a b =>
      simpa [comparisonCount, remainingReplies] using ih decisions

def fix (index length decisions : Nat) : List FixCall :=
  let (moved, downCalls) := down index length decisions
  let upCalls :=
    if moved then []
    else up index (decisions / 2 ^ comparisonCount downCalls)
  .len :: (downCalls ++ upCalls).map .sift

theorem fix_moved (index length decisions : Nat) (calls : List Call)
    (moved : down index length decisions = (true, calls)) :
    fix index length decisions = .len :: calls.map .sift := by
  simp [fix, moved]

theorem fix_still (index length decisions : Nat) (calls : List Call)
    (still : down index length decisions = (false, calls)) :
    fix index length decisions =
      .len :: (calls ++ up index (remainingReplies decisions calls)).map .sift := by
  simp [fix, still, counted_replies]

theorem fix_singleton (decisions : Nat) : fix 0 1 decisions = [.len] := by
  simp [fix, down_leaf 0 1 decisions (by decide), up_root]

end GoLean.Container.Heap
