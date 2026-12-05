import GoLean.Encoding.Binary.EndianRead
import GoLean.Encoding.Binary.EndianPut

namespace GoLean.Encoding.Binary

inductive ValueItem where
  | field (width components : Nat) (boolean : Bool)
  | blank (width : Nat)
  | ignored

private def available (width length offset capacity : Nat) : Bool :=
  if width = 1 then offset < length else offset + width ≤ capacity

private def putCell (big : Bool) (width offset word : Nat)
    (cells : List (BitVec 8)) : List (BitVec 8) :=
  cells.take offset ++ (putWord big width word (cells.drop offset)).2

private def readComponents (big : Bool) (width length : Nat) (cells : List (BitVec 8)) :
    Nat → Nat → Option (List Nat) × Nat
  | 0, offset => (some [], offset)
  | count + 1, offset =>
    if available width length offset cells.length then
      let value := (readWord big width (cells.drop offset)).getD 0
      let (rest, after) := readComponents big width length cells count (offset + width)
      (rest.map (value :: ·), after)
    else (none, offset)

private def writeComponents (big : Bool) (width length : Nat) :
    List Nat → Nat → List (BitVec 8) → Bool × Nat × List (BitVec 8)
  | [], offset, cells => (true, offset, cells)
  | word :: rest, offset, cells =>
    if available width length offset cells.length then
      writeComponents big width length rest (offset + width) (putCell big width offset word cells)
    else (false, offset, cells)

def decoderValue (big : Bool) (length : Nat) (cells : List (BitVec 8)) :
    List ValueItem → Nat → List Nat → Bool × Nat × List Nat
  | [], offset, words => (true, offset, words)
  | .ignored :: rest, offset, words => decoderValue big length cells rest offset words
  | .blank width :: rest, offset, words => decoderValue big length cells rest (offset + width) words
  | .field width count boolean :: rest, offset, words =>
    let (field, next) := readComponents big width length cells count offset
    match field with
    | none => (false, next, words)
    | some field =>
      let value := if boolean then field.map (fun n => if n = 0 then 0 else 1) else field
      let (ok, after, tail) := decoderValue big length cells rest next (words.drop count)
      (ok, after, value ++ tail)

def encoderValue (big : Bool) (length : Nat) :
    List ValueItem → Nat → List Nat → List (BitVec 8) → Bool × Nat × List (BitVec 8)
  | [], offset, _, cells => (true, offset, cells)
  | .ignored :: rest, offset, words, cells => encoderValue big length rest offset words cells
  | .blank width :: rest, offset, words, cells =>
    if offset + width ≤ cells.length then
      let cleared := cells.take offset ++ List.replicate width 0 ++ cells.drop (offset + width)
      encoderValue big length rest (offset + width) words cleared
    else (false, offset, cells)
  | .field width count boolean :: rest, offset, words, cells =>
    let input := words.take count
    let input := if boolean then input.map (fun n => if n = 0 then 0 else 1) else input
    let (ok, next, after) := writeComponents big width length input offset cells
    if ok then encoderValue big length rest next (words.drop count) after
    else (false, next, after)

theorem decoderValue_blank (big : Bool) (length width offset : Nat) (cells : List (BitVec 8))
    (rest : List ValueItem) (words : List Nat) :
    decoderValue big length cells (.blank width :: rest) offset words =
      decoderValue big length cells rest (offset + width) words :=
  rfl

theorem encoderValue_blank (big : Bool) (length width offset : Nat) (cells : List (BitVec 8))
    (words : List Nat) (fits : offset + width ≤ cells.length) :
    encoderValue big length [.blank width] offset words cells =
      (true, offset + width, cells.take offset ++ List.replicate width 0 ++ cells.drop (offset + width)) := by
  simp [encoderValue, fits]

/-- A byte component checks the visible slice, while a wider component
uses a two-index slice and therefore checks the backing capacity. -/
private def componentFits (width length capacity offset : Nat) : Bool :=
  if width = 1 then decide (offset < length) else decide (offset + width ≤ capacity)

private def plannedRead (big : Bool) (width : Nat) (tail : List (BitVec 8)) : Nat :=
  let leading := tail.take width
  if leading.length = width then
    (if big then leading else leading.reverse).foldl (fun value byte => value * 256 + byte.toNat) 0
  else 0

private theorem readWord_planned (big : Bool) (width : Nat) (tail : List (BitVec 8)) :
    (readWord big width tail).getD 0 = plannedRead big width tail := by
  by_cases fits : width ≤ tail.length
  · simp [readWord, plannedRead, Nat.not_lt_of_ge fits, Nat.min_eq_left fits, Nat.mul_comm _ 256]
  · have short : tail.length < width := Nat.lt_of_not_ge fits
    simp [readWord, plannedRead, short, Nat.min_eq_right (Nat.le_of_lt short), Nat.ne_of_lt short]

/-- Plan the component offsets before reading. Only the successful prefix
advances the cursor. A field commits no value until all components fit. -/
private def readPlan (big : Bool) (width length : Nat) (cells : List (BitVec 8))
    (count offset : Nat) : Option (List Nat) × Nat :=
  let accepted := (List.range' offset count width).takeWhile (componentFits width length cells.length)
  (if accepted.length = count then some (accepted.map fun start =>
    plannedRead big width (cells.drop start)) else none,
    offset + width * accepted.length)

private theorem readComponents_plan (big : Bool) (width length : Nat) (cells : List (BitVec 8))
    (count offset : Nat) :
    readComponents big width length cells count offset = readPlan big width length cells count offset := by
  induction count generalizing offset with
  | zero => simp [readComponents, readPlan]
  | succ count ih =>
    by_cases fits : available width length offset cells.length = true
    · have step : componentFits width length cells.length offset = true := by
        simpa [available, componentFits] using fits
      simp only [readComponents, fits, ↓reduceIte, ih, readPlan, List.range'_succ,
        List.takeWhile_cons, step, List.length_cons, Nat.succ.injEq, List.map_cons, readWord_planned]
      split <;> simp [Nat.mul_add] <;> omega
    · have step : componentFits width length cells.length offset = false := by
        simpa [available, componentFits, Bool.eq_false_iff] using fits
      simp [readComponents, fits, readPlan, List.range'_succ, step]

private theorem putCell_length (big : Bool) (width offset word : Nat) (cells : List (BitVec 8)) :
    (putCell big width offset word cells).length = cells.length := by
  unfold putCell putWord
  split
  · simp
  · rw [List.length_append, List.length_append, List.length_take, List.length_drop]
    change min offset cells.length +
      (((List.range width).map fun index =>
        BitVec.ofNat 8 (word / 256 ^ (if big then width - 1 - index else index))).length +
        ((cells.drop offset).length - width)) = cells.length
    simp only [List.length_map, List.length_range, List.length_drop] at *
    omega

private def plannedPut (big : Bool) (width offset word : Nat)
    (cells : List (BitVec 8)) : List (BitVec 8) :=
  if offset + width ≤ cells.length then
    let encoded := (List.range width).map fun column =>
      let lane := if big then width - 1 - column else column
      BitVec.ofNat 8 (word / 256 ^ lane)
    cells.take offset ++ encoded ++ cells.drop (offset + width)
  else cells

private theorem putCell_planned (big : Bool) (width offset word : Nat) (cells : List (BitVec 8)) :
    putCell big width offset word cells = plannedPut big width offset word cells := by
  by_cases starts : offset ≤ cells.length
  · by_cases fits : offset + width ≤ cells.length
    · have enough : ¬ (cells.drop offset).length < width := by simp; omega
      simp only [putCell, putWord, enough, ↓reduceIte, plannedPut, fits, List.append_assoc,
        List.drop_drop]
      rfl
    · have short : cells.length - offset < width := by omega
      simp [putCell, plannedPut, putWord, short, fits]
  · have past : ¬ offset + width ≤ cells.length := by omega
    by_cases zero : width = 0
    · subst width
      simp only [putCell, plannedPut, Nat.add_zero, starts, ↓reduceIte, putWord, Nat.not_lt_zero, List.drop_zero]
      change cells.take offset ++ ([] ++ cells.drop offset) = cells
      simp
    · have short : cells.length - offset < width := by omega
      simp [putCell, plannedPut, putWord, short, past]

/-- Pair the input words with their component offsets. Writes stop at the
first address outside the original view, and the admitted writes are
committed even if a later component of the same field fails. -/
private def writePlan (big : Bool) (width length : Nat)
    (words : List Nat) (offset : Nat) (cells : List (BitVec 8)) : Bool × Nat × List (BitVec 8) :=
  let events := (List.range' offset words.length width).zip words
  let accepted := events.takeWhile (fun event => componentFits width length cells.length event.1)
  (decide (accepted.length = words.length), offset + width * accepted.length,
    accepted.foldl (fun storage event => plannedPut big width event.1 event.2 storage) cells)

private theorem writeComponents_plan (big : Bool) (width length : Nat)
    (words : List Nat) (offset : Nat) (cells : List (BitVec 8)) :
    writeComponents big width length words offset cells = writePlan big width length words offset cells := by
  induction words generalizing offset cells with
  | nil => simp [writeComponents, writePlan]
  | cons word rest ih =>
    by_cases fits : available width length offset cells.length = true
    · have step : componentFits width length cells.length offset = true := by
        simpa [available, componentFits] using fits
      have plannedSize : (plannedPut big width offset word cells).length = cells.length := by
        rw [← putCell_planned]
        exact putCell_length _ _ _ _ _
      simp [writeComponents, fits, ih, writePlan, List.range'_succ, step, putCell_planned,
        plannedSize, Nat.mul_add] <;> omega
    · have step : componentFits width length cells.length offset = false := by
        simpa [available, componentFits, Bool.eq_false_iff] using fits
      simp [writeComponents, fits, writePlan, List.range'_succ, step]

private def normalizeBool (word : Nat) : Nat := if word = 0 then 0 else 1

/-- Decode according to the ordered field plans. A completed field replaces
its input words; blank or ignored fields do not touch the backing bytes. -/
private def decoderPlan (big : Bool) (length : Nat) (cells : List (BitVec 8)) :
    List ValueItem → Nat → List Nat → Bool × Nat × List Nat
  | [], offset, words => (true, offset, words)
  | .ignored :: rest, offset, words => decoderPlan big length cells rest offset words
  | .blank width :: rest, offset, words => decoderPlan big length cells rest (offset + width) words
  | .field width count boolean :: rest, offset, words =>
    let (field, next) := readPlan big width length cells count offset
    match field with
    | none => (false, next, words)
    | some field =>
      let (ok, after, tail) := decoderPlan big length cells rest next (words.drop count)
      (ok, after, (if boolean then field.map normalizeBool else field) ++ tail)

/-- Encode according to the ordered field plans. Blank fields clear just
their reserved interval, while an ignored field is a no-op. -/
private def encoderPlan (big : Bool) (length : Nat) :
    List ValueItem → Nat → List Nat → List (BitVec 8) → Bool × Nat × List (BitVec 8)
  | [], offset, _, cells => (true, offset, cells)
  | .ignored :: rest, offset, words, cells => encoderPlan big length rest offset words cells
  | .blank width :: rest, offset, words, cells =>
    if offset + width ≤ cells.length then
      encoderPlan big length rest (offset + width) words
        (cells.take offset ++ List.replicate width 0 ++ cells.drop (offset + width))
    else (false, offset, cells)
  | .field width count boolean :: rest, offset, words, cells =>
    let input := (words.take count).map (if boolean then normalizeBool else id)
    let (ok, next, after) := writePlan big width length input offset cells
    if ok then encoderPlan big length rest next (words.drop count) after
    else (false, next, after)

theorem decoderValue_spec (big : Bool) (length : Nat) (cells : List (BitVec 8))
    (items : List ValueItem) (offset : Nat) (words : List Nat) :
    decoderValue big length cells items offset words = decoderPlan big length cells items offset words := by
  induction items generalizing offset words with
  | nil => rfl
  | cons item rest ih =>
    cases item <;> simp [decoderValue, decoderPlan, readComponents_plan, ih] <;> rfl

theorem encoderValue_spec (big : Bool) (length : Nat) (items : List ValueItem)
    (offset : Nat) (words : List Nat) (cells : List (BitVec 8)) :
    encoderValue big length items offset words cells = encoderPlan big length items offset words cells := by
  induction items generalizing offset words cells with
  | nil => rfl
  | cons item rest ih =>
    cases item with
    | ignored => exact ih _ _ _
    | blank width => simp [encoderValue, encoderPlan, ih]
    | field width count boolean =>
      cases boolean <;> simp [encoderValue, encoderPlan, writeComponents_plan, ih] <;> rfl

end GoLean.Encoding.Binary
