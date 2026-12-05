import GoLean.Container.Heap.Down

namespace GoLean.Container.Heap

inductive InitCall where
  | len
  | sift (call : Call)

private def isLess : Call → Bool
  | .less .. => true
  | .swap .. => false

def initSifts (parents length decisions : Nat) : List Call :=
  match parents with
  | 0 => []
  | index + 1 =>
    let calls := (down index length decisions).2
    calls ++ initSifts index length (decisions / 2 ^ calls.countP isLess)

def init (length decisions : Nat) : List InitCall :=
  .len :: (initSifts (length / 2) length decisions).map .sift

theorem init_len_first (length decisions : Nat) :
    (init length decisions).head? = some .len := rfl

theorem init_sifts (length decisions : Nat) :
    (init length decisions).tail = (initSifts (length / 2) length decisions).map .sift := rfl

def comparisonCount : List Call → Nat
  | [] => 0
  | .less .. :: tail => 1 + comparisonCount tail
  | .swap .. :: tail => comparisonCount tail

private theorem countP_isLess (calls : List Call) :
    calls.countP isLess = comparisonCount calls := by
  induction calls with
  | nil => rfl
  | cons call calls ih =>
    cases call <;> simp [List.countP_cons, isLess, comparisonCount, ih, Nat.add_comm]

/-- Execute an explicit parent schedule using the original decision
script and a running count of preceding Less calls. Swap consumes no bit. -/
def scheduledSifts (length decisions consumed : Nat) : List Nat → List Call
  | [] => []
  | parent :: remaining =>
    let calls := (down parent length (decisions / 2 ^ consumed)).2
    calls ++ scheduledSifts length decisions (consumed + comparisonCount calls) remaining

private theorem initSifts_schedule (parents length decisions consumed : Nat) :
    initSifts parents length (decisions / 2 ^ consumed) =
      scheduledSifts length decisions consumed (List.range parents).reverse := by
  induction parents generalizing consumed with
  | zero => rfl
  | succ parent ih =>
    simp only [List.range_succ, List.reverse_append, List.reverse_cons,
      List.reverse_nil, List.nil_append, List.cons_append, scheduledSifts, initSifts]
    rw [countP_isLess, Nat.div_div_eq_div_mul, ← Nat.pow_add, ih]

theorem init_decreasing_parents (length decisions : Nat) :
    init length decisions =
      .len :: (scheduledSifts length decisions 0 (List.range (length / 2)).reverse).map .sift := by
  have schedule := initSifts_schedule (length / 2) length decisions 0
  simp only [Nat.pow_zero, Nat.div_one] at schedule
  rw [init, schedule]

theorem init_leaves (decisions : Nat) :
    init 0 decisions = [.len] ∧ init 1 decisions = [.len] := by
  exact ⟨rfl, rfl⟩

end GoLean.Container.Heap
