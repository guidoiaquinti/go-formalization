import GoLean.Index.Suffixarray.Sais

namespace GoLean.Index.Suffixarray

inductive RecurseStorage where
  | old | middle | fresh

structure RecurseView (width : Nat) where
  sorted : List (BitVec width)
  packed : List (BitVec width)
  storage : RecurseStorage
  oldHead : Option (BitVec width)
  middleHead : Option (BitVec width)

private def recurse (sort : List Nat → Int → SaisResult width)
    (sa old : List (BitVec width)) (n : Nat) : RecurseView width :=
  let midLen := sa.length - 2*n
  let middle := (sa.drop n).take midLen
  let text := sa.drop (n+midLen)
  let useMiddle := old.length < midLen
  let input := if useMiddle then middle else old
  let fresh := input.length < n
  let head := if fresh then 0 else (input.headD 0).toInt
  let result := sort (text.map BitVec.toNat) head
  let marker := some (BitVec.ofInt width result.scratchHead)
  ⟨result.order,text,if fresh then .fresh else if useMiddle then .middle else .old,
    if fresh || useMiddle then old.head? else marker,
    if !fresh && useMiddle then marker else middle.head?⟩

def recurse32 := recurse sais32
def recurse64 := recurse sais64

theorem recurse32_tail (sa old : List (BitVec 32)) (n : Nat) :
    (recurse32 sa old n).packed = sa.drop (n + (sa.length - 2*n)) := rfl

theorem recurse64_tail (sa old : List (BitVec 64)) (n : Nat) :
    (recurse64 sa old n).packed = sa.drop (n + (sa.length - 2*n)) := rfl

/-- The subproblem occupies the final n cells. The middle window and old
scratch compete by length, with ties going to old scratch. -/
def RecurseView.IsSortedPacked (result : RecurseView width)
    (sa old : List (BitVec width)) (n : Nat) : Prop :=
  let middleLength := sa.length - 2 * n
  let text := sa.drop (sa.length - n)
  let keys := text.map BitVec.toNat
  let offsets := result.sorted.map BitVec.toNat
  result.packed = text ∧
  offsets.Perm (List.range n) ∧
  offsets.Pairwise (fun i j => keys.drop i ≤ keys.drop j) ∧
  result.storage = (if max old.length middleLength < n then .fresh
    else if old.length < middleLength then .middle else .old) ∧
  result.oldHead = (if middleLength ≤ old.length ∧ n ≤ old.length then
    some (BitVec.ofInt width (-1)) else old.head?) ∧
  result.middleHead = (if old.length < middleLength ∧ n ≤ middleLength then
    some (BitVec.ofInt width (-1)) else (sa.drop n |>.take middleLength).head?)

private theorem recurse_spec (sort : List Nat → Int → SaisResult width)
    (sortSpec : ∀ keys marker, keys.length ≤ 2 ^ width → (sort keys marker).IsSuffixOrder keys marker)
    (sa old : List (BitVec width)) (n : Nat)
    (room : 2 * n ≤ sa.length) (nontrivial : 1 < n) (fits : n ≤ 2 ^ width) :
    (recurse sort sa old n).IsSortedPacked sa old n := by
  let middleLength := sa.length - 2 * n
  let middle := (sa.drop n).take middleLength
  let text := sa.drop (sa.length - n)
  have cut : n + middleLength = sa.length - n := by dsimp [middleLength]; omega
  have middleSize : middle.length = middleLength := by
    simp only [middle, List.length_take, List.length_drop]
    apply Nat.min_eq_left
    dsimp [middleLength]
    omega
  have textSize : (text.map BitVec.toNat).length = n := by
    simp only [text, List.length_map, List.length_drop]
    omega
  have sorted (head : Int) :
      ((sort (text.map BitVec.toNat) head).order.map BitVec.toNat).Perm (List.range n) ∧
      ((sort (text.map BitVec.toNat) head).order.map BitVec.toNat).Pairwise
        (fun i j => (text.map BitVec.toNat).drop i ≤ (text.map BitVec.toNat).drop j) ∧
      (sort (text.map BitVec.toNat) head).scratchHead = -1 := by
    have result := sortSpec (text.map BitVec.toNat) head (by rwa [textSize])
    simpa [SaisResult.IsSuffixOrder, textSize, Nat.not_le.mpr nontrivial] using result
  dsimp [RecurseView.IsSortedPacked, recurse]
  have cut' : n + (sa.length - 2 * n) = sa.length - n := cut
  have middleSize' : ((sa.drop n).take (sa.length - 2 * n)).length = sa.length - 2 * n :=
    middleSize
  dsimp [text] at sorted
  rw [cut']
  by_cases useMiddle : old.length < sa.length - 2 * n
  · have maxLen := Nat.max_eq_right (Nat.le_of_lt useMiddle)
    by_cases fresh : sa.length - 2 * n < n
    · simp only [useMiddle, decide_true, ite_true, middleSize', fresh, maxLen,
        Bool.or_true, Bool.not_true, Bool.false_and, ite_false, Nat.not_le.mpr useMiddle,
        Nat.not_le.mpr fresh, false_and, and_false, sorted] <;> simp
    · simp only [useMiddle, decide_true, ite_true, middleSize', fresh, maxLen,
        decide_false, Bool.false_or, Bool.not_false, Bool.true_and, ite_false,
        Nat.not_le.mpr useMiddle, Nat.le_of_not_gt fresh, false_and, sorted, and_self] <;> simp
  · have maxLen := Nat.max_eq_left (Nat.le_of_not_gt useMiddle)
    by_cases fresh : old.length < n
    · simp only [useMiddle, decide_false, ite_false, fresh, maxLen, decide_true,
        Bool.true_or, Bool.not_true, Bool.false_and, ite_true, Nat.not_le.mpr fresh,
        and_false, false_and, sorted] <;> simp
    · simp only [useMiddle, decide_false, ite_false, fresh, maxLen, Bool.false_or,
        Bool.not_false, Bool.true_and, Nat.le_of_not_gt useMiddle, Nat.le_of_not_gt fresh,
        false_and, sorted, and_self] <;> simp

theorem recurse32_spec (sa old : List (BitVec 32)) (n : Nat)
    (room : 2 * n ≤ sa.length) (nontrivial : 1 < n) (fits : n ≤ 2 ^ 32) :
    (recurse32 sa old n).IsSortedPacked sa old n :=
  recurse_spec sais32 sais32_spec sa old n room nontrivial fits

theorem recurse64_spec (sa old : List (BitVec 64)) (n : Nat)
    (room : 2 * n ≤ sa.length) (nontrivial : 1 < n) (fits : n ≤ 2 ^ 64) :
    (recurse64 sa old n).IsSortedPacked sa old n :=
  recurse_spec sais64 sais64_spec sa old n room nontrivial fits

end GoLean.Index.Suffixarray
