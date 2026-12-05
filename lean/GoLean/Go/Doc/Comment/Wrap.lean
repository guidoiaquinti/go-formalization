import GoLean.Go.Doc.Comment.LineLayout
import GoLean.Sort.Search
import GoLean.Unicode.Utf8.RuneCount

namespace GoLean.Go.Doc.Comment

private abbrev Word := List UInt8
private abbrev Score := Int × Int

private def plus (a b : Score) : Score := (a.1 + b.1, a.2 + b.2)

private def scoreLT (a b : Score) : Bool := a.1 < b.1 || (a.1 == b.1 && a.2 < b.2)

private def totalRunes (words : List Word) : Array Nat :=
  (words.foldl (fun (total : Array Nat) word =>
    total.push (total.back! + GoLean.Unicode.Utf8.runeCountInString (word.map UInt8.toNat) + 1))
    #[0])

private def weight (words : Array Word) (total : Array Nat) (width : Int) (left right : Nat) :
    Score :=
  let n := (total[right]?.getD 0 : Int) - 1 - (total[left]?.getD 0 : Int)
  if right == words.size && n ≤ width then (0, 0)
  else
    let punctuation := (wrapPenalty (words[right - 1]?.getD [])).getD 64
    let difference := width - n
    let square := difference * difference
    if n > width then (square, punctuation) else (0, square + punctuation)

private def retire (prefer : Nat → Nat → Bool) : List Nat → List Nat
  | first :: second :: rest =>
    if prefer second first then retire prefer (second :: rest) else first :: second :: rest
  | rest => rest

private def fire (bridge : Nat → Nat → Bool) : List Nat → List Nat
  | newest :: previous :: rest =>
    if bridge previous newest then fire bridge (previous :: rest) else newest :: previous :: rest
  | rest => rest

private structure WrapScan where
  scores : Array Score
  previous : Array Nat
  candidates : List Nat

private def nextWrap (count : Nat) (lineWeight : Nat → Nat → Score)
    (state : WrapScan) (current : Nat) : WrapScan :=
  let chosen := state.candidates.headD 0
  let scores := state.scores.push (plus (state.scores[chosen]?.getD (0, 0)) (lineWeight chosen current))
  let cost := fun left right => plus (scores[left]?.getD (0, 0)) (lineWeight left right)
  let bridge := fun a b =>
    let k := current + GoLean.Sort.search (Int.ofNat (count + 1 - current))
      (fun delta => scoreLT (cost b (current + delta)) (cost a (current + delta)))
    k > count || !scoreLT (cost b k) (cost current k)
  let candidates := retire (fun a b => !scoreLT (cost b (current + 1)) (cost a (current + 1)))
    state.candidates
  let candidates := (fire bridge candidates.reverse).reverse
  let candidates :=
    if scoreLT (cost current count) (cost (candidates.getLast?.getD 0) count) then
      let hired := candidates ++ [current]
      match hired with
      | [a, b] => if !scoreLT (cost a (current + 1)) (cost b (current + 1)) then [b] else hired
      | _ => hired
    else candidates
  ⟨scores, state.previous.push chosen, candidates⟩

private def unwind (previous : Array Nat) : Nat → Nat → Option (List Nat)
  | _, 0 => some [0]
  | 0, _ + 1 => none
  | fuel + 1, right + 1 => do
    let left ← previous[right + 1]?
    if left < right + 1 then
      return (← unwind previous fuel left) ++ [right + 1]
    else none

private def buildWrap (count : Nat) (lineWeight : Nat → Nat → Score) : Option (List Nat) :=
  let scanned := ((List.range count).drop 1).foldl
    (nextWrap count lineWeight) ⟨#[(0, 0)], #[0], [0]⟩
  let previous := scanned.previous.push (scanned.candidates.headD 0)
  unwind previous count count

/-- Go 1.27.0, src/go/doc/comment/text.go:196–329. Uses the pinned score
    ordering and retire/fire/hire deque with binary search in the bridge.
    The two Go backtracking passes are represented by one reconstruction.
    The score arithmetic is mathematical and assumes native operations
    do not wrap. Inputs are sequences of nonempty documentation words. -/
def wrap (words : List Word) (width : Int) : Option (List Nat) :=
  if words.isEmpty then none else
    buildWrap words.length (weight words.toArray (totalRunes words) width)

private theorem unwind_spec (previous : Array Nat) (fuel index : Nat) (breaks : List Nat)
    (result : unwind previous fuel index = some breaks) :
    breaks.head? = some 0 ∧ breaks.getLast? = some index ∧
      breaks.Pairwise (· < ·) ∧ (∀ b ∈ breaks, b ≤ index) := by
  induction fuel generalizing index breaks with
  | zero =>
    cases index with
    | zero => simp [unwind] at result; simp [← result]
    | succ index => simp [unwind] at result
  | succ fuel ih =>
    cases index with
    | zero => simp [unwind] at result; simp [← result]
    | succ index =>
      cases entry : previous[index + 1]? with
      | none => simp [unwind, entry] at result
      | some left =>
        by_cases advances : left < index + 1
        · cases prior : unwind previous fuel left with
          | none => simp [unwind, entry, advances, prior] at result
          | some before =>
            have equal : before ++ [index + 1] = breaks := by
              simpa [unwind, entry, advances, prior] using result
            subst breaks
            obtain ⟨start, last, ordered, bounds⟩ := ih left before prior
            refine ⟨?_, by simp, ?_, ?_⟩
            · cases before <;> simp_all
            · exact List.pairwise_append.mpr ⟨ordered, by simp,
                fun a ha b hb => by have h := bounds a ha; simp at hb; omega⟩
            · intro b member
              rcases List.mem_append.mp member with earlier | latest
              · exact Nat.le_trans (bounds b earlier) (Nat.le_of_lt advances)
              · simp at latest; omega
        · simp [unwind, entry, advances] at result

/-- A successful reconstruction partitions the input in order and
    includes both the initial zero and the final word index. -/
theorem wrap_breaks (words : List Word) (width : Int) (breaks : List Nat)
    (result : wrap words width = some breaks) :
    breaks.head? = some 0 ∧ breaks.getLast? = some words.length ∧
      breaks.Pairwise (· < ·) ∧ (∀ b ∈ breaks, b ≤ words.length) := by
  unfold wrap at result
  split at result
  · contradiction
  · exact unwind_spec _ _ _ breaks result

theorem wrap_empty (width : Int) : wrap [] width = none := rfl

theorem wrap_single (word : Word) (width : Int) :
    wrap [word] width = some [0, 1] := rfl

/-- The extra retirement after hiring resolves a two-word line break
    exactly when the split strictly improves the score. -/
theorem wrap_two (a b : Word) (width : Int) :
    let words := [a, b]
    let line := weight words.toArray (totalRunes words) width
    wrap words width =
      if scoreLT (plus (line 0 1) (line 1 2)) (line 0 2) then some [0, 1, 2]
      else some [0, 2] := by
  simp only [wrap, List.isEmpty_cons, Bool.false_eq_true, ite_false, List.length_cons, List.length_nil]
  generalize weight [a, b].toArray (totalRunes [a, b]) width = line
  simp only [buildWrap]
  change unwind ((nextWrap 2 line ⟨#[(0, 0)], #[0], [0]⟩ 1).previous.push
    ((nextWrap 2 line ⟨#[(0, 0)], #[0], [0]⟩ 1).candidates.headD 0)) 2 2 = _
  have init (right : Nat) : plus (0, 0) (line 0 right) = line 0 right := by
    rcases line 0 right with ⟨a, b⟩
    simp [plus]
  by_cases comparison : scoreLT (plus (line 0 1) (line 1 2)) (line 0 2) = true
  · have opposite : scoreLT (line 0 2) (plus (line 0 1) (line 1 2)) = false := by
      apply Bool.eq_false_iff.mpr
      intro backward
      simp only [scoreLT, Bool.or_eq_true, Bool.and_eq_true, decide_eq_true_eq, beq_iff_eq] at comparison backward
      omega
    simp [nextWrap, retire, fire, init, comparison, opposite, unwind]
  · simp [nextWrap, retire, fire, init, comparison, unwind]

private def lexBefore (a b : Score) : Bool :=
  if a.1 = b.1 then decide (a.2 < b.2) else decide (a.1 < b.1)

private theorem scoreLT_lex (a b : Score) : scoreLT a b = lexBefore a b := by
  by_cases equal : a.1 = b.1 <;> simp [scoreLT, lexBefore, equal]

private def wordUnits (word : Word) : Nat :=
  GoLean.Unicode.Utf8.runeCountInString (word.map UInt8.toNat) + 1

private def appendTotal (totals : Array Nat) (word : Word) : Array Nat :=
  totals.push (totals.back! + wordUnits word)

private theorem foldTotals_prefix (words : List Word) (totals : Array Nat) (index : Nat)
    (inside : index < totals.size) :
    (words.foldl appendTotal totals)[index]? = totals[index]? := by
  induction words generalizing totals with
  | nil => rfl
  | cons word rest ih =>
    rw [List.foldl_cons, ih _ (by simpa [appendTotal] using Nat.lt_succ_of_lt inside)]
    simp [appendTotal, Array.getElem?_push, Nat.ne_of_lt inside]

private theorem foldTotals_at (words : List Word) (totals : Array Nat) (index : Nat)
    (inside : index < words.length) :
    (words.foldl appendTotal totals)[totals.size + index]? =
      some (totals.back! + ((words.take (index + 1)).map wordUnits).sum) := by
  induction words generalizing totals index with
  | nil => simp at inside
  | cons word rest ih =>
    cases index with
    | zero =>
      rw [List.foldl_cons]
      simp only [Nat.add_zero, List.take_succ_cons, List.take_zero, List.map_cons, List.map_nil,
        List.sum_cons, List.sum_nil]
      rw [foldTotals_prefix _ _ _ (by simp [appendTotal])]
      simp [appendTotal]
    | succ index =>
      rw [List.foldl_cons]
      have offset : totals.size + (index + 1) = (appendTotal totals word).size + index := by
        simp [appendTotal]
        omega
      rw [offset, ih _ _ (by simpa using inside)]
      simp [appendTotal, List.take_succ_cons, Nat.add_assoc]

private theorem totalRunes_prefix (words : List Word) (i : Nat) (inRange : i ≤ words.length) :
    (totalRunes words)[i]? = some (((words.take i).map wordUnits).sum) := by
  change (words.foldl appendTotal #[0])[i]? = _
  cases i with
  | zero => rw [foldTotals_prefix _ _ _ (by decide)]; rfl
  | succ i =>
    have inside : i < words.length := by omega
    simpa [Nat.add_comm] using foldTotals_at words #[0] i inside

private theorem foldTotals_size (words : List Word) (totals : Array Nat) :
    (words.foldl appendTotal totals).size = totals.size + words.length := by
  induction words generalizing totals with
  | nil => simp
  | cons word rest ih =>
    simp [List.foldl_cons, ih, appendTotal]
    omega

private def prefixRunes (words : List Word) (endIndex : Nat) : Nat :=
  if endIndex ≤ words.length then ((words.take endIndex).map wordUnits).sum else 0

private theorem totalRunes_get (words : List Word) (i : Nat) :
    ((totalRunes words)[i]?).getD 0 = prefixRunes words i := by
  by_cases inRange : i ≤ words.length
  · simp [totalRunes_prefix words i inRange, prefixRunes, inRange]
  · have size : (totalRunes words).size = 1 + words.length := foldTotals_size words #[0]
    have outside : (totalRunes words).size ≤ i := by omega
    simp [Array.getElem?_eq_none outside, prefixRunes, inRange]

private def referenceWeight (words : List Word) (width : Int) (left right : Nat) : Score :=
  let length := (prefixRunes words right : Int) - 1 - (prefixRunes words left : Int)
  let punctuation : Int := (((words[right - 1]?.getD []).getLast?.map fun c =>
    if c ∈ ([44, 46, 58, 59] : List UInt8) then (0 : Nat) else 64).getD 64 : Nat)
  let difference := width - length
  let square := difference * difference
  if width < length then (square, punctuation)
  else if right = words.length then (0, 0)
  else (0, square + punctuation)

private theorem weight_reference (words : List Word) (width : Int) (left right : Nat) :
    weight words.toArray (totalRunes words) width left right =
      referenceWeight words width left right := by
  simp only [weight, referenceWeight, List.size_toArray, List.getElem?_toArray,
    totalRunes_get, wrapPenalty_spec]
  cases (words[right - 1]?.getD []).getLast? <;>
    simp only [Option.map, Option.getD]
  all_goals
    generalize (prefixRunes words right : Int) - 1 - (prefixRunes words left : Int) = n
    by_cases over : width < n
    · have notFit : ¬ n ≤ width := by omega
      simp [over, notFit]
    · have fit : n ≤ width := by omega
      simp [over, fit]

private def retirePrefix (prefer : Nat → Nat → Bool) (queue : List Nat) : Nat :=
  ((queue.zip queue.tail).takeWhile fun pair => prefer pair.2 pair.1).length

private theorem retire_dropPrefix (prefer : Nat → Nat → Bool) (queue : List Nat) :
    retire prefer queue = queue.drop (retirePrefix prefer queue) := by
  match queue with
  | [] => rfl
  | [_] => rfl
  | first :: second :: rest =>
    by_cases h : prefer second first = true
    · simp [retire, retirePrefix, h, List.zip_cons_cons, retire_dropPrefix prefer (second :: rest)]
    · simp [retire, retirePrefix, h, List.zip_cons_cons]
termination_by queue.length

private def fireBack (bridge : Nat → Nat → Bool) (queue : List Nat) : List Nat :=
  if _large : 1 < queue.length then
    if bridge (queue.dropLast.getLast?.getD 0) (queue.getLast?.getD 0) then
      fireBack bridge queue.dropLast
    else queue
  else queue
termination_by queue.length
decreasing_by simp; omega

private theorem fireBack_reflect (bridge : Nat → Nat → Bool) (newestFirst : List Nat) :
    fireBack bridge newestFirst.reverse = (fire bridge newestFirst).reverse := by
  match newestFirst with
  | [] => simp [fireBack, fire]
  | [newest] => simp [fireBack, fire]
  | newest :: previous :: rest =>
    rw [fireBack]
    by_cases h : bridge previous newest = true
    · simpa [fire, h] using fireBack_reflect bridge (previous :: rest)
    · simp [fire, h]
termination_by newestFirst.length

/-- The Go slice transition uses the front for retirement and the end
    for firing. The list implementation instead runs its firing loop
    from the head of a reversed queue. -/
private def sliceStep (count : Nat) (lineWeight : Nat → Nat → Score)
    (state : WrapScan) (current : Nat) : WrapScan :=
  let chosen := state.candidates.headD 0
  let scores := state.scores.push (plus (state.scores[chosen]?.getD (0, 0)) (lineWeight chosen current))
  let cost := fun left right => plus (scores[left]?.getD (0, 0)) (lineWeight left right)
  let bridge := fun a b =>
    let k := current + GoLean.Sort.search (Int.ofNat (count + 1 - current))
      (fun delta => lexBefore (cost b (current + delta)) (cost a (current + delta)))
    k > count || !lexBefore (cost b k) (cost current k)
  let retired := state.candidates.drop (retirePrefix
    (fun newer older => !lexBefore (cost older (current + 1)) (cost newer (current + 1)))
    state.candidates)
  let kept := fireBack bridge retired
  let hired := if lexBefore (cost current count) (cost (kept.getLast?.getD 0) count) then
    let extended := kept ++ [current]
    match extended with
    | [a, b] => if !lexBefore (cost a (current + 1)) (cost b (current + 1)) then [b] else extended
    | _ => extended
  else kept
  ⟨scores, state.previous.push chosen, hired⟩

private theorem nextWrap_slice (count : Nat) (lineWeight : Nat → Nat → Score)
    (state : WrapScan) (current : Nat) :
    nextWrap count lineWeight state current = sliceStep count lineWeight state current := by
  have fireEq (bridge : Nat → Nat → Bool) (queue : List Nat) :
      (fire bridge queue.reverse).reverse = fireBack bridge queue := by
    simpa using (fireBack_reflect bridge queue.reverse).symm
  simp only [nextWrap, sliceStep, scoreLT_lex, retire_dropPrefix, fireEq]

/-- Every scan uses the same lexicographic branch decisions and writes the
    same predecessor as the slice-based deque. This does not assume the
    queue is already optimal or the bridge predicate monotone. -/
theorem wrap_sliceDeque (words : List Word) (width : Int) :
    wrap words width =
      if words.isEmpty then none else
        let count := words.length
        let initial : WrapScan := ⟨#[(0, 0)], #[0], [0]⟩
        let queue := ((List.range count).drop 1).foldl
          (sliceStep count (weight words.toArray (totalRunes words) width)) initial
        unwind (queue.previous.push (queue.candidates.headD 0)) count count := by
  have stepEq : nextWrap words.length (weight words.toArray (totalRunes words) width) =
      sliceStep words.length (weight words.toArray (totalRunes words) width) := by
    funext state current
    exact nextWrap_slice _ _ state current
  simp only [wrap, buildWrap, stepEq]

/-- The slice-form deque can be supplied the independent rune-prefix
    score without changing the reconstructed result. The score uses
    the exact punctuation surcharge and drops the fitting final-line
    cost. Global optimality is a separate property. -/
theorem wrap_sliceDeque_scores (words : List Word) (width : Int) :
    wrap words width = (if words.isEmpty then none else
      let count := words.length
      let queue := ((List.range count).drop 1).foldl (sliceStep count (referenceWeight words width))
        ⟨#[(0, 0)], #[0], [0]⟩
      unwind (queue.previous.push (queue.candidates.headD 0)) count count) := by
  have eq : weight words.toArray (totalRunes words) width = referenceWeight words width := by
    funext left right
    exact weight_reference words width left right
  rw [wrap_sliceDeque, eq]

end GoLean.Go.Doc.Comment
