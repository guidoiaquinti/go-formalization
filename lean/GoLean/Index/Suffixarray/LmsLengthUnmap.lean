import Init.Data.Array.Lemmas
import Init.Data.BitVec.Lemmas

namespace GoLean.Index.Suffixarray

private def lmsStarts (text : List Nat) : List Nat :=
  let (_, _, starts) := text.zipIdx.reverse.foldl (fun (next, isS, starts) (value, index) =>
    if value < next then (value, true, starts)
    else if value > next && isS then (value, false, (index + 1) :: starts)
    else (value, isS, starts)) (0, false, [])
  starts

private def packed (wordSize : Nat) (text : List Nat) : BitVec wordSize :=
  let raw : BitVec wordSize := text.reverse.foldl
    (fun acc c => (acc <<< 8) ||| BitVec.ofNat wordSize ((c + 1) % 256)) (0 : BitVec wordSize)
  ~~~raw

private def storeLengths (text : List Nat) (byteText : Bool) :
    List Nat → Array (BitVec width) → Array (BitVec width)
  | [], sa => sa
  | [j], sa => sa.set! (j / 2) 0
  | j :: k :: tail, sa =>
    let count := k + 1 - j
    let plain := BitVec.ofNat width count
    let value := if byteText && count ≤ width / 8 then
        let encoded := packed width ((text.drop j).take count)
        if encoded.toNat ≥ text.length then encoded else plain
      else plain
    storeLengths text byteText (k :: tail) (sa.set! (j / 2) value)

def lengthByte32 (text : List Nat) (sa : Array (BitVec 32)) := storeLengths text true (lmsStarts text) sa
def lengthByte64 (text : List Nat) (sa : Array (BitVec 64)) := storeLengths text true (lmsStarts text) sa
def length32 (text : List Nat) (sa : Array (BitVec 32)) := storeLengths text false (lmsStarts text) sa
def length64 (text : List Nat) (sa : Array (BitVec 64)) := storeLengths text false (lmsStarts text) sa

private def unmapSlots (text : List Nat) (sa : Array (BitVec width)) (size num : Nat) : Array (BitVec width) :=
  let positions := (lmsStarts text).map (BitVec.ofNat width) |>.toArray
  let start := size - num
  let mapped := (List.range num).foldl (fun working j => working.set! (start + j) positions[j]!) sa
  (List.range num).foldl (fun working j => working.set! j mapped[start + mapped[j]!.toNat]!) mapped

def unmapByte32 (text : List Nat) (sa : Array (BitVec 32)) (size num : Nat) := unmapSlots text sa size num
def unmapByte64 (text : List Nat) (sa : Array (BitVec 64)) (size num : Nat) := unmapSlots text sa size num
def unmap32 (text : List Nat) (sa : Array (BitVec 32)) (size num : Nat) := unmapSlots text sa size num
def unmap64 (text : List Nat) (sa : Array (BitVec 64)) (size num : Nat) := unmapSlots text sa size num

/-- Classify a symbol from its next symbol and the next symbol's type,
    then keep the L-to-S boundaries in increasing text order. -/
private def classifyStarts (offset : Nat) : List Nat → Bool × List Nat
  | [] => (false, [])
  | symbol :: rest =>
    let (nextS, starts) := classifyStarts (offset + 1) rest
    let next := rest.headD 0
    let thisS := if symbol = next then nextS else symbol < next
    (thisS, if !thisS && nextS then (offset + 1) :: starts else starts)

private theorem classifyStarts_scan (text : List Nat) (offset : Nat) :
    (text.zipIdx offset).foldr (fun (value, index) (next, isS, starts) =>
      if value < next then (value, true, starts)
      else if value > next && isS then (value, false, (index + 1) :: starts)
      else (value, isS, starts)) (0, false, []) =
      (text.headD 0, (classifyStarts offset text).1, (classifyStarts offset text).2) := by
  induction text generalizing offset with
  | nil => rfl
  | cons symbol rest ih =>
    simp only [List.zipIdx_cons, List.foldr_cons, ih, List.headD_cons, classifyStarts]
    generalize rest.headD 0 = following
    by_cases smaller : symbol < following
    · simp [smaller, show symbol ≠ following by omega]
    · by_cases larger : following < symbol
      · cases (classifyStarts (offset + 1) rest).1 <;> simp [smaller, larger, show symbol ≠ following by omega]
      · have same : symbol = following := by omega
        cases (classifyStarts (offset + 1) rest).1 <;> simp [same]

private theorem lmsStarts_spec (text : List Nat) :
    lmsStarts text = (classifyStarts 0 text).2 := by
  unfold lmsStarts
  rw [List.foldl_reverse, classifyStarts_scan]

private theorem classifyStarts_spacing (text : List Nat) (offset : Nat) :
    let (firstS, starts) := classifyStarts offset text
    starts.Pairwise (fun a b => a + 2 ≤ b) ∧
    (∀ i ∈ starts, offset + 1 + (if firstS then 1 else 0) ≤ i) ∧
    starts.length * 2 + (if firstS then 1 else 0) ≤ text.length := by
  induction text generalizing offset with
  | nil => simp [classifyStarts]
  | cons symbol rest ih =>
    cases h : classifyStarts (offset + 1) rest with
    | mk nextS starts =>
      have old := ih (offset + 1)
      rw [h] at old
      dsimp only at old
      obtain ⟨ordered, lower, count⟩ := old
      simp only [classifyStarts, h]
      generalize (if symbol = rest.headD 0 then nextS else decide (symbol < rest.headD 0)) = thisS
      cases thisS <;> cases nextS <;>
        simp only [Bool.not_false, Bool.not_true, Bool.true_and, Bool.false_and,
          ite_true, ite_false, Bool.false_eq_true, List.length_cons, List.pairwise_cons,
          List.mem_cons, Nat.add_zero] at lower count ⊢
      · exact ⟨ordered, fun i hi => by have h := lower i hi; omega, by omega⟩
      · refine ⟨⟨fun i hi => by have h := lower i hi; omega, ordered⟩, ?_, by omega⟩
        intro i hi
        rcases hi with rfl | hi
        · omega
        · have h := lower i hi
          omega
      · exact ⟨ordered, fun i hi => by have h := lower i hi; omega, by omega⟩
      · exact ⟨ordered, fun i hi => by have h := lower i hi; omega, by omega⟩

/-- The first byte is the low base-256 digit. The final complement is
    taken after projection to the storage width. -/
private def packedDigits (width : Nat) (text : List Nat) : BitVec width :=
  ~~~BitVec.ofNat width (text.foldr (fun c acc => 256 * acc + (c + 1) % 256) 0)

private theorem packed_spec (width : Nat) (text : List Nat) :
    packed width text = packedDigits width text := by
  have digit (c acc : Nat) :
      BitVec.ofNat width ((c + 1) % 256) ||| (BitVec.ofNat width acc <<< 8) =
        BitVec.ofNat width (256 * acc + (c + 1) % 256) := by
    have shift : BitVec.ofNat width (acc <<< 8) = BitVec.ofNat width acc <<< 8 := by
      apply BitVec.eq_of_toNat_eq
      simp [Nat.shiftLeft_eq, Nat.mod_mul_mod]
    rw [← shift, ← BitVec.ofNat_or, Nat.or_comm,
      ← Nat.shiftLeft_add_eq_or_of_lt (by omega : (c + 1) % 256 < 2 ^ 8)]
    simp [Nat.shiftLeft_eq, Nat.mul_comm]
  have folded :
      text.foldr (fun c (acc : BitVec width) => (acc <<< 8) ||| BitVec.ofNat width ((c + 1) % 256)) 0 =
        BitVec.ofNat width (text.foldr (fun c acc => 256 * acc + (c + 1) % 256) 0) := by
    induction text with
    | nil => rfl
    | cons c rest ih =>
      simp only [List.foldr_cons, ih]
      rw [BitVec.or_comm, digit]
  simp only [packed, packedDigits, List.foldl_reverse, folded]

private def lengthWord (text : List Nat) (byteText : Bool) (start : Nat)
    (next : Option Nat) : BitVec width :=
  match next with
  | none => 0
  | some stop =>
    let length := stop + 1 - start
    let encoded := packedDigits width ((text.drop start).take length)
    if byteText && length ≤ width / 8 && text.length ≤ encoded.toNat then encoded
    else BitVec.ofNat width length

private def lengthPatches (text : List Nat) (byteText : Bool) (starts : List Nat) :
    List (Nat × BitVec width) :=
  (starts.zip (starts.drop 1 |>.map some |>.concat none)).map fun (start, next) =>
    (start / 2, lengthWord text byteText start next)

private theorem storeLengths_patches (text : List Nat) (byteText : Bool) (starts : List Nat)
    (sa : Array (BitVec width)) :
    storeLengths text byteText starts sa =
      (lengthPatches text byteText starts).foldl (fun a (i, value) => a.set! i value) sa := by
  induction starts generalizing sa with
  | nil => rfl
  | cons first rest ih =>
    cases rest with
    | nil => rfl
    | cons next tail =>
      simp only [storeLengths, lengthPatches, List.drop_succ_cons, List.drop_zero,
        List.map_cons, List.concat_cons, List.zip_cons_cons, List.foldl_cons, lengthWord, packed_spec]
      rw [ih]
      congr 1
      by_cases eligible : byteText = true ∧ next + 1 ≤ width / 8 + first
      · simp [eligible]
      · simp [eligible]

private def applyPatches (sa : Array α) (patches : List (Nat × α)) : Array α :=
  patches.foldl (fun a (i, value) => a.set! i value) sa

private theorem applyPatches_size (sa : Array α) (patches : List (Nat × α)) :
    (applyPatches sa patches).size = sa.size := by
  induction patches generalizing sa with
  | nil => rfl
  | cons patch rest ih =>
    obtain ⟨index, value⟩ := patch
    change (applyPatches (sa.set! index value) rest).size = sa.size
    rw [ih, Array.size_set!]

private theorem applyPatches_at [Inhabited α] (sa : Array α) (patches : List (Nat × α))
    (index : Nat) (inside : index < sa.size) :
    (applyPatches sa patches)[index]! =
      ((patches.reverse.find? (fun p => p.1 == index)).map Prod.snd).getD sa[index]! := by
  induction patches generalizing sa with
  | nil => rfl
  | cons patch rest ih =>
    obtain ⟨cell, value⟩ := patch
    change (applyPatches (sa.set! cell value) rest)[index]! = _
    rw [ih _ (by simpa using inside)]
    cases found : rest.reverse.find? (fun p => p.1 == index) with
    | some p => simp [List.find?_append, found]
    | none =>
      by_cases same : cell = index
      · subst cell
        rw [Array.getElem!_set!_self _ _ _ inside]
        simp [List.find?_append, found]
      · rw [Array.getElem!_set!_ne _ _ _ _ same]
        simp [List.find?_append, found, same]

private def LengthMatches (text : List Nat) (byteText : Bool)
    (input output : Array (BitVec width)) : Prop :=
  let patches : List (Nat × BitVec width) := lengthPatches text byteText (classifyStarts 0 text).2
  ((classifyStarts 0 text).2).Pairwise (fun a b => a / 2 < b / 2) ∧
  output.size = input.size ∧
  ∀ i, i < input.size → output[i]! =
    ((patches.reverse.find? (fun p => p.1 == i)).map Prod.snd).getD input[i]!

private theorem lengthMatches (text : List Nat) (byteText : Bool) (sa : Array (BitVec width)) :
    LengthMatches text byteText sa (storeLengths text byteText (lmsStarts text) sa) := by
  rw [lmsStarts_spec, storeLengths_patches]
  have spaced := (classifyStarts_spacing text 0).1
  exact ⟨spaced.imp (by intro a b h; omega), applyPatches_size _ _, applyPatches_at _ _⟩

private def writeWindow (sa : Array α) (start count : Nat) (value : Nat → α) : Array α :=
  (List.range count).foldl (fun a j => a.set! (start + j) (value j)) sa

private theorem writeWindow_size (sa : Array α) (start count : Nat) (value : Nat → α) :
    (writeWindow sa start count value).size = sa.size := by
  induction count with
  | zero => rfl
  | succ count ih =>
    unfold writeWindow
    rw [List.range_succ, List.foldl_append]
    change ((writeWindow sa start count value).set! (start + count) (value count)).size = _
    rw [Array.size_set!, ih]

private theorem writeWindow_at [Inhabited α] (sa : Array α) (start count : Nat) (value : Nat → α)
    (fits : start + count ≤ sa.size) (i : Nat) :
    (writeWindow sa start count value)[i]! =
      if start ≤ i ∧ i < start + count then value (i - start) else sa[i]! := by
  induction count with
  | zero =>
    rw [ite_eq_right (by omega : ¬ (start ≤ i ∧ i < start + 0))]
    rfl
  | succ count ih =>
    have prev : start + count ≤ sa.size := by omega
    have length : (writeWindow sa start count value).size = sa.size := writeWindow_size _ _ _ _
    have expand : writeWindow sa start (count + 1) value =
        (writeWindow sa start count value).set! (start + count) (value count) := by
      simp [writeWindow, List.range_succ, List.foldl_append]
    rw [expand]
    by_cases last : i = start + count
    · subst i
      have inside : start + count < (writeWindow sa start count value).size := by omega
      rw [Array.getElem!_set!_self _ _ _ inside]
      simp
    · rw [Array.getElem!_set!_ne _ _ _ _ (Ne.symm last), ih prev]
      have same : (start ≤ i ∧ i < start + (count + 1)) ↔ (start ≤ i ∧ i < start + count) := by omega
      simp only [same]

private def UnmapMatches (text : List Nat) (size num : Nat)
    (input output : Array (BitVec width)) : Prop :=
  let positions := (classifyStarts 0 text).2.map (BitVec.ofNat width) |>.toArray
  let start := size - num
  output.size = input.size ∧
  ∀ i, output[i]! =
    if i < num then positions[input[i]!.toNat]!
    else if start ≤ i ∧ i < size then positions[i - start]!
    else input[i]!

private theorem unmapMatches (text : List Nat) (size num : Nat) (sa : Array (BitVec width))
    (fits : size ≤ sa.size) (disjoint : num + num ≤ size)
    (valid : ∀ i, i < num → sa[i]!.toNat < num) :
    UnmapMatches text size num sa (unmapSlots text sa size num) := by
  unfold UnmapMatches unmapSlots
  rw [lmsStarts_spec]
  let positions := (classifyStarts 0 text).2.map (BitVec.ofNat width) |>.toArray
  let start := size - num
  let mapped := writeWindow sa start num (fun j => positions[j]!)
  let result := writeWindow mapped 0 num (fun j => mapped[start + mapped[j]!.toNat]!)
  have headWindow : result =
      (List.range num).foldl (fun working j => working.set! j mapped[start + mapped[j]!.toNat]!) mapped := by
    simp [result, writeWindow]
  change ((List.range num).foldl (fun working j => working.set! j mapped[start + mapped[j]!.toNat]!) mapped).size =
    sa.size ∧ ∀ i, ((List.range num).foldl
      (fun working j => working.set! j mapped[start + mapped[j]!.toNat]!) mapped)[i]! =
    if i < num then positions[sa[i]!.toNat]!
    else if start ≤ i ∧ i < size then positions[i - start]!
    else sa[i]!
  rw [← headWindow]
  have mappedSize : mapped.size = sa.size := writeWindow_size _ _ _ _
  have resultSize : result.size = mapped.size := writeWindow_size _ _ _ _
  refine ⟨resultSize.trans mappedSize, fun i => ?_⟩
  have sum : start + num = size := by dsimp [start]; omega
  have tail : start + num ≤ sa.size := by omega
  have head : 0 + num ≤ mapped.size := by omega
  have mapAt := writeWindow_at sa start num (fun j => positions[j]!) tail
  change result[i]! = _
  rw [writeWindow_at mapped 0 num _ head i]
  by_cases inPrefix : i < num
  · have beforeTail : ¬ (start ≤ i ∧ i < start + num) := by dsimp [start]; omega
    have inStorage : start ≤ start + sa[i]!.toNat ∧ start + sa[i]!.toNat < start + num :=
      ⟨Nat.le_add_right _ _, by have bound := valid i inPrefix; omega⟩
    simp [inPrefix, mapped, mapAt, beforeTail, inStorage]
  · have outside : ¬ (0 ≤ i ∧ i < 0 + num) := by omega
    rw [ite_eq_right outside]
    simpa [sum, inPrefix] using mapAt i

theorem lengthByte32_spec (text : List Nat) (sa : Array (BitVec 32)) :
    LengthMatches text true sa (lengthByte32 text sa) := lengthMatches text true sa
theorem lengthByte64_spec (text : List Nat) (sa : Array (BitVec 64)) :
    LengthMatches text true sa (lengthByte64 text sa) := lengthMatches text true sa
theorem length32_spec (text : List Nat) (sa : Array (BitVec 32)) :
    LengthMatches text false sa (length32 text sa) := lengthMatches text false sa
theorem length64_spec (text : List Nat) (sa : Array (BitVec 64)) :
    LengthMatches text false sa (length64 text sa) := lengthMatches text false sa

theorem unmapByte32_spec (text : List Nat) (sa : Array (BitVec 32)) (size num : Nat)
    (fits : size ≤ sa.size) (textSize : size = text.length)
    (lmsCount : num = (classifyStarts 0 text).2.length) (valid : ∀ i, i < num → sa[i]!.toNat < num) :
    UnmapMatches text size num sa (unmapByte32 text sa size num) := by
  have capacity := (classifyStarts_spacing text 0).2.2
  exact unmapMatches text size num sa fits (by omega) valid
theorem unmapByte64_spec (text : List Nat) (sa : Array (BitVec 64)) (size num : Nat)
    (fits : size ≤ sa.size) (textSize : size = text.length)
    (lmsCount : num = (classifyStarts 0 text).2.length) (valid : ∀ i, i < num → sa[i]!.toNat < num) :
    UnmapMatches text size num sa (unmapByte64 text sa size num) := by
  have capacity := (classifyStarts_spacing text 0).2.2
  exact unmapMatches text size num sa fits (by omega) valid
theorem unmap32_spec (text : List Nat) (sa : Array (BitVec 32)) (size num : Nat)
    (fits : size ≤ sa.size) (textSize : size = text.length)
    (lmsCount : num = (classifyStarts 0 text).2.length) (valid : ∀ i, i < num → sa[i]!.toNat < num) :
    UnmapMatches text size num sa (unmap32 text sa size num) := by
  have capacity := (classifyStarts_spacing text 0).2.2
  exact unmapMatches text size num sa fits (by omega) valid
theorem unmap64_spec (text : List Nat) (sa : Array (BitVec 64)) (size num : Nat)
    (fits : size ≤ sa.size) (textSize : size = text.length)
    (lmsCount : num = (classifyStarts 0 text).2.length) (valid : ∀ i, i < num → sa[i]!.toNat < num) :
    UnmapMatches text size num sa (unmap64 text sa size num) := by
  have capacity := (classifyStarts_spacing text 0).2.2
  exact unmapMatches text size num sa fits (by omega) valid

theorem lengthByte32_terminal : lengthByte32 [2, 1, 3] #[9, 9, 9] = #[0, 9, 9] := rfl
theorem lengthByte64_terminal : lengthByte64 [2, 1, 3] #[9, 9, 9] = #[0, 9, 9] := rfl
theorem length32_terminal : length32 [2, 1, 3] #[9, 9, 9] = #[0, 9, 9] := rfl
theorem length64_terminal : length64 [2, 1, 3] #[9, 9, 9] = #[0, 9, 9] := rfl

theorem unmapByte32_single : unmapByte32 [2, 1, 3] #[0, 9, 9, 10] 3 1 = #[1, 9, 1, 10] := rfl
theorem unmapByte64_single : unmapByte64 [2, 1, 3] #[0, 9, 9, 10] 3 1 = #[1, 9, 1, 10] := rfl
theorem unmap32_single : unmap32 [2, 1, 3] #[0, 9, 9, 10] 3 1 = #[1, 9, 1, 10] := rfl
theorem unmap64_single : unmap64 [2, 1, 3] #[0, 9, 9, 10] 3 1 = #[1, 9, 1, 10] := rfl

end GoLean.Index.Suffixarray
