import GoLean.Go.Doc.Comment.IsHeading
import GoLean.Go.Doc.Comment.ListMarker
import GoLean.Go.Doc.Comment.OldHeading

namespace GoLean.Go.Doc.Comment

private abbrev InputLine := List (BitVec 8)

inductive SpanKind where
  | code | heading | list | oldHeading | paragraph
  deriving DecidableEq

structure ParsedSpan where
  start : Nat
  stop : Nat
  kind : SpanKind

private def spanIndented (line : InputLine) : Bool :=
  indented (line.map (fun b => UInt8.ofNat b.toNat))

private def countIndented (force : Nat) : Nat → Bool → List InputLine → Nat
  | _, _, [] => 0
  | index, listOK, line :: rest =>
    if line.isEmpty || index < force || spanIndented line || (listOK && isList line) then
      1 + countIndented force (index + 1) (listOK && !line.isEmpty) rest
    else 0

private def trimEnd (predicate : InputLine → Bool) (start stop : Nat) (lines : List InputLine) :
    Nat :=
  stop - (((lines.drop start).take (stop - start)).reverse.takeWhile predicate).length

private def probablyCodeStart (line : InputLine) : Bool :=
  line.getLast? == some 123#8 || line.getLast? == some 92#8

private inductive SpanStep where
  | retry (force : Nat)
  | emit (stop force : Nat) (kind : SpanKind)

private def classifyUnindented (width : Nat) (lines : List InputLine)
    (start stop : Nat) (first : InputLine) : Option SpanKind :=
  if stop - start != 1 then some .paragraph
  else if isHeading first then some .heading
  else Option.map (fun old => if old then SpanKind.oldHeading else SpanKind.paragraph)
    (isOldHeading first lines (BitVec.ofNat width start))

private def stepSpan (width : Nat) (lines : List InputLine) (start force : Nat) : Option SpanStep := do
  let first := (lines[start]?.getD [])
  if start < force || spanIndented first then
    let listOK := isList first && start < force
    let runEnd := start + 1 + countIndented force (start + 1) listOK (lines.drop (start + 1))
    let stop := trimEnd List.isEmpty start runEnd lines
    let stop := if (lines[stop]?.bind List.head?) == some 125#8 then stop + 1 else stop
    return .emit stop force (if isList first then .list else .code)
  else
    let runEnd := start + 1 +
      ((lines.drop (start + 1)).takeWhile (fun line => !line.isEmpty && !spanIndented line)).length
    let next := (lines[runEnd]?.getD [])
    let previous := (lines[runEnd - 1]?.getD [])
    let (stop, force) :=
      if !next.isEmpty && !isList next then
        if isList previous then (trimEnd isList start runEnd lines, runEnd)
        else if probablyCodeStart previous then (runEnd - 1, runEnd)
        else (runEnd, force)
      else (runEnd, force)
    if stop == start && start < force then return .retry force
    let kind ← classifyUnindented width lines start stop first
    return .emit stop force kind

private def spanScanWithWatchdog (width : Nat) (lines : List InputLine)
    (exhausted : Option (List ParsedSpan)) : Nat → Nat → Nat → Option (List ParsedSpan)
  | fuel, offset, force => do
    let start := offset + ((lines.drop offset).takeWhile List.isEmpty).length
    if start ≥ lines.length then return []
    match fuel with
    | 0 => exhausted
    | fuel + 1 =>
      match ← stepSpan width lines start force with
      | .retry force =>
        if start < force then spanScanWithWatchdog width lines exhausted fuel start force else none
      | .emit stop force kind => do
        if start < stop ∧ stop ≤ lines.length then
          let rest ← spanScanWithWatchdog width lines exhausted fuel stop force
          return ⟨start, stop, kind⟩ :: rest
        else none

private abbrev spanScan (width : Nat) (lines : List InputLine) :=
  spanScanWithWatchdog width lines none

/-- Go 1.27.0, src/go/doc/comment/parse.go:360–493. The width is the
    native int width used for the old-heading lookup. None models a panic.
    An empty output list represents the nil slice returned by Go.
    The input is the line slice already prepared by the caller. -/
def parseSpans (width : Nat) (lines : List InputLine) : Option (List ParsedSpan) :=
  spanScan width lines (2 * lines.length) 0 0

private theorem retry_wasUnforced (width : Nat) (lines : List InputLine)
    (start force next : Nat) (retry : stepSpan width lines start force = some (.retry next)) :
    force ≤ start := by
  by_cases forced : start < force
  · simp [stepSpan, forced] at retry
  · omega

/-- An unforced line costs at most two iterations, while a forced line
    has already used its retry. Skipping lines also consumes their budget. -/
private def iterationsLeft (length offset force : Nat) : Nat :=
  2 * (length - offset) - (if offset < force then 1 else 0)

private theorem retry_reducesIterations (length offset start force next : Nat)
    (skip : offset ≤ start) (inside : start < length) (unforced : force ≤ start)
    (forced : start < next) :
    iterationsLeft length start next < iterationsLeft length offset force := by
  by_cases same : offset = start
  · subst offset
    simp [iterationsLeft, forced, Nat.not_lt.mpr unforced]
    omega
  · by_cases old : offset < force <;> simp [iterationsLeft, forced, old] <;> omega

private theorem emit_reducesIterations (length offset stop force next : Nat)
    (advanced : offset < stop) (inside : stop ≤ length) :
    iterationsLeft length stop next < iterationsLeft length offset force := by
  by_cases a : stop < next <;> by_cases b : offset < force <;>
    simp [iterationsLeft, a, b] <;> omega

private theorem spanScan_watchdogIrrelevant (width : Nat) (lines : List InputLine)
    (fuel offset force : Nat) (budget : iterationsLeft lines.length offset force ≤ fuel)
    (fallback : Option (List ParsedSpan)) :
    spanScanWithWatchdog width lines fallback fuel offset force =
      spanScan width lines fuel offset force := by
  induction fuel generalizing offset force with
  | zero =>
    simp only [spanScan, spanScanWithWatchdog]
    split
    · rfl
    · rename_i inside
      unfold iterationsLeft at budget
      split at budget <;> omega
  | succ fuel ih =>
    simp only [spanScan, spanScanWithWatchdog]
    split
    · rfl
    · rename_i inside
      let start := offset + ((lines.drop offset).takeWhile List.isEmpty).length
      have fromOffset : offset ≤ start := Nat.le_add_right _ _
      have within : start < lines.length := Nat.lt_of_not_ge inside
      cases hstep : stepSpan width lines start force with
      | none => rfl
      | some step =>
        cases step with
        | retry next =>
          dsimp only [bind, Option.bind]
          split
          · rename_i forced
            have unforced := retry_wasUnforced width lines start force next hstep
            have smaller := retry_reducesIterations lines.length offset start force next
              fromOffset within unforced forced
            exact ih start next (by omega)
          · rfl
        | emit stop next kind =>
          dsimp only [bind, Option.bind]
          split
          · rename_i safe
            have smaller := emit_reducesIterations lines.length offset stop force next
              (Nat.lt_of_le_of_lt fromOffset safe.1) safe.2
            rw [ih stop next (by omega)]
          · rfl

/-- The watchdog cannot be reached: even an arbitrary alternative value
    for watchdog exhaustion leaves the whole result unchanged. -/
theorem parseSpans_watchdogIrrelevant (width : Nat) (lines : List InputLine)
    (fallback : Option (List ParsedSpan)) :
    spanScanWithWatchdog width lines fallback (2 * lines.length) 0 0 = parseSpans width lines := by
  exact spanScan_watchdogIrrelevant width lines _ 0 0 (by simp [iterationsLeft]) fallback

private theorem spanScan_ordered (width : Nat) (lines : List InputLine)
    (fuel offset force : Nat) (spans : List ParsedSpan)
    (found : spanScan width lines fuel offset force = some spans) :
    (∀ span ∈ spans, offset ≤ span.start ∧ span.start < span.stop ∧ span.stop ≤ lines.length) ∧
      spans.Pairwise (fun left right => left.stop ≤ right.start) := by
  induction fuel generalizing offset force spans with
  | zero =>
    simp only [spanScan, spanScanWithWatchdog] at found
    split at found
    · simp_all
    · contradiction
  | succ fuel ih =>
    simp only [spanScan, spanScanWithWatchdog] at found
    split at found
    · simp_all
    · rename_i h
      generalize hstep : stepSpan width lines
        (offset + ((lines.drop offset).takeWhile List.isEmpty).length) force = result at found
      cases result with
      | none => contradiction
      | some step =>
        cases step with
        | retry next =>
          dsimp only [bind, Option.bind] at found
          split at found
          · obtain ⟨range, order⟩ := ih _ _ _ found
            exact ⟨fun span member => let ⟨a, b, c⟩ := range span member
              ⟨by omega, b, c⟩, order⟩
          · contradiction
        | emit stop next kind =>
          dsimp only [bind, Option.bind] at found
          split at found
          · rename_i safe
            cases hrest : spanScan width lines fuel stop next with
            | none => simp [hrest] at found
            | some rest =>
              have equal : ⟨offset + ((lines.drop offset).takeWhile List.isEmpty).length, stop, kind⟩ ::
                  rest = spans := by simpa [hrest] using found
              subst spans
              obtain ⟨ranges, order⟩ := ih _ _ _ hrest
              refine ⟨?_, List.pairwise_cons.mpr ⟨fun s inTail => (ranges s inTail).1, order⟩⟩
              intro s member
              rcases List.mem_cons.mp member with rfl | inTail
              · exact ⟨Nat.le_add_right _ _, safe.1, safe.2⟩
              · obtain ⟨a, b, c⟩ := ranges s inTail
                exact ⟨by omega, b, c⟩
          · contradiction

theorem parseSpans_ordered (width : Nat) (lines : List InputLine) (spans : List ParsedSpan)
    (found : parseSpans width lines = some spans) :
    (∀ span ∈ spans, span.start < span.stop ∧ span.stop ≤ lines.length) ∧
      spans.Pairwise (fun left right => left.stop ≤ right.start) := by
  obtain ⟨ranges, order⟩ := spanScan_ordered width lines _ 0 0 spans found
  exact ⟨fun span member => (ranges span member).2, order⟩

theorem parseSpans_allBlank (width : Nat) (lines : List InputLine)
    (blank : ∀ line ∈ lines, line = []) : parseSpans width lines = some [] := by
  have all : lines.takeWhile List.isEmpty = lines := by
    induction lines with
    | nil => rfl
    | cons first tail ih =>
      have firstEmpty := blank first (by simp)
      have rest := ih (fun line member => blank line (by simp [member]))
      subst first
      simp [rest]
  unfold parseSpans
  generalize 2 * lines.length = fuel
  cases fuel <;> simp [spanScan, spanScanWithWatchdog, all]

/-- Every single indented, nonblank line has one span, with list
    classification determined by its actual list marker. -/
theorem parseSpans_singleIndented (width : Nat) (first : InputLine)
    (nonblank : first ≠ []) (leading : spanIndented first = true) :
    parseSpans width [first] = some [⟨0, 1,
      if isList first then .list else .code⟩] := by
  simp [parseSpans, spanScan, spanScanWithWatchdog, stepSpan, nonblank, leading, countIndented, trimEnd]

private structure IndentedPrefix where
  count : Nat
  allowList : Bool
  scanning : Bool

private def recordIndented (force : Nat) (state : IndentedPrefix) (line : InputLine × Nat) :
    IndentedPrefix :=
  if !state.scanning then state else
  if line.1.isEmpty || line.2 < force || spanIndented line.1 || (state.allowList && isList line.1)
  then ⟨state.count + 1, state.allowList && !line.1.isEmpty, true⟩
  else {state with scanning := false}

private theorem stoppedIndented (force index : Nat) (lines : List InputLine)
    (count : Nat) (listOK : Bool) :
    (lines.zipIdx index).foldl (recordIndented force) ⟨count, listOK, false⟩ =
      ⟨count, listOK, false⟩ := by
  induction lines generalizing index with
  | nil => rfl
  | cons line rest ih => simpa [List.zipIdx_cons, recordIndented] using ih (index + 1)

private theorem countIndented_fold (force index : Nat) (listOK : Bool)
    (lines : List InputLine) (count : Nat) :
    ((lines.zipIdx index).foldl (recordIndented force) ⟨count, listOK, true⟩).count =
      count + countIndented force index listOK lines := by
  induction lines generalizing index listOK count with
  | nil => simp [countIndented]
  | cons line rest ih =>
    simp only [List.zipIdx_cons, List.foldl_cons, recordIndented, Bool.not_true, Bool.false_eq_true,
      ite_false, countIndented]
    split
    · simpa only [Nat.add_assoc] using ih (index + 1) (listOK && !line.isEmpty) (count + 1)
    · simp [stoppedIndented]

/-- Classify an unindented range after repair. Exactly one line is required
    for either heading kind, and a new heading takes precedence. -/
private def unindentedKind (width : Nat) (lines : List InputLine)
    (start stop : Nat) (first : InputLine) : Option SpanKind :=
  if stop = start + 1 then
    if isHeading first then some .heading else
      (isOldHeading first lines (BitVec.ofNat width start)).map
        (fun old => if old then .oldHeading else .paragraph)
  else some .paragraph

private theorem unindentedKind_eq (width : Nat) (lines : List InputLine)
    (start stop : Nat) (first : InputLine) :
    classifyUnindented width lines start stop first = unindentedKind width lines start stop first := by
  have oneLine : stop - start = 1 ↔ stop = start + 1 := by omega
  by_cases single : stop = start + 1
  · simp [classifyUnindented, unindentedKind, single]
  · have notOne : stop - start ≠ 1 := fun h => single (oneLine.mp h)
    simp [classifyUnindented, unindentedKind, notOne, single]

/-- Repair is considered only when the immediately following line is
    nonblank and not a list item. Move a trailing run of list markers,
    or just the final likely code opener, into the forced region. -/
private def unindentedRepair (lines : List InputLine) (start runEnd force : Nat) :
    Nat × Nat :=
  let next := lines[runEnd]?.getD []
  let previous := lines[runEnd - 1]?.getD []
  if next.isEmpty || isList next then (runEnd, force)
  else if isList previous then
    let finalItems := (((lines.drop start).take (runEnd - start)).reverse.takeWhile isList).length
    (runEnd - finalItems, runEnd)
  else if previous.getLast? = some 123 ∨ previous.getLast? = some 92 then (runEnd - 1, runEnd)
  else (runEnd, force)

private def spanRule (width : Nat) (lines : List InputLine)
    (start force : Nat) : Option SpanStep := do
  let first := lines[start]?.getD []
  if start < force || spanIndented first then
    let suffix := lines.drop (start + 1)
    let after := (suffix.zipIdx (start + 1)).foldl (recordIndented force)
      ⟨start + 1, isList first && start < force, true⟩
    let stop := after.count -
      (((lines.drop start).take (after.count - start)).reverse.takeWhile List.isEmpty).length
    let closing := (lines[stop]?.bind List.head?) = some 125
    return .emit (if closing then stop + 1 else stop) force (if isList first then .list else .code)
  else
    let runEnd := start + 1 +
      ((lines.drop (start + 1)).takeWhile (fun line => !line.isEmpty && !spanIndented line)).length
    let (stop, nextForce) := unindentedRepair lines start runEnd force
    if stop = start ∧ start < nextForce then return .retry nextForce
    let kind ← unindentedKind width lines start stop first
    return .emit stop nextForce kind

private theorem unindentedRepair_eq (lines : List InputLine) (start runEnd force : Nat) :
    unindentedRepair lines start runEnd force =
      let next := lines[runEnd]?.getD []
      let previous := lines[runEnd - 1]?.getD []
      if !next.isEmpty && !isList next then
        if isList previous then (trimEnd isList start runEnd lines, runEnd)
        else if probablyCodeStart previous then (runEnd - 1, runEnd)
        else (runEnd, force)
      else (runEnd, force) := by
  cases empty : (lines[runEnd]?.getD []).isEmpty <;>
    cases listed : isList (lines[runEnd]?.getD []) <;>
    simp [unindentedRepair, empty, listed, trimEnd, probablyCodeStart, Bool.or_eq_true]

private theorem spanRule_eq (width : Nat) (lines : List InputLine) (start force : Nat) :
    stepSpan width lines start force = spanRule width lines start force := by
  unfold stepSpan spanRule
  dsimp only
  split
  · simp [countIndented_fold, trimEnd]
  · rw [← unindentedRepair_eq]
    generalize unindentedRepair lines start _ force = repaired
    rcases repaired with ⟨stop, nextForce⟩
    simp [unindentedKind_eq, Bool.and_eq_true]

private inductive SpanEvent where
  | force (start limit : Nat)
  | block (span : ParsedSpan)

private def SpanEvent.emitted : SpanEvent → Option ParsedSpan
  | .force .. => none
  | .block span => some span

/-- Trace the forced retries and emitted blocks separately. A retry stays
    at the same line while changing the force boundary. Skipping leading
    blanks happens before either kind of event. -/
private def spanEvents (width : Nat) (lines : List InputLine) :
    Nat → Nat → Nat → Option (List SpanEvent)
  | fuel, offset, force => do
    let start := offset + ((lines.drop offset).takeWhile List.isEmpty).length
    if start ≥ lines.length then return []
    match fuel with
    | 0 => none
    | fuel + 1 =>
      match ← spanRule width lines start force with
      | .retry limit =>
        if start < limit then
          let tail ← spanEvents width lines fuel start limit
          return .force start limit :: tail
        else none
      | .emit stop limit kind =>
        if start < stop ∧ stop ≤ lines.length then
          let tail ← spanEvents width lines fuel stop limit
          return .block ⟨start, stop, kind⟩ :: tail
        else none

private theorem spanScan_events (width : Nat) (lines : List InputLine)
    (fuel offset force : Nat) :
    spanScan width lines fuel offset force =
      (spanEvents width lines fuel offset force).map (List.filterMap SpanEvent.emitted) := by
  induction fuel generalizing offset force with
  | zero =>
    simp only [spanScan, spanScanWithWatchdog, spanEvents]
    split <;> rfl
  | succ fuel ih =>
    simp only [spanScan, spanScanWithWatchdog, spanEvents, spanRule_eq]
    split
    · rfl
    · let start := offset + ((lines.drop offset).takeWhile List.isEmpty).length
      cases h : spanRule width lines start force with
      | none => rfl
      | some step =>
        cases step with
        | retry limit =>
          dsimp only [bind, Option.bind]
          split
          · rw [show spanScanWithWatchdog width lines none fuel start limit = _ from ih start limit]
            cases spanEvents width lines fuel start limit <;> rfl
          · rfl
        | emit stop limit kind =>
          dsimp only [bind, Option.bind]
          split
          · rw [show spanScanWithWatchdog width lines none fuel stop limit = _ from ih stop limit]
            cases spanEvents width lines fuel stop limit <;> rfl
          · rfl

/-- The result is exactly the emitted subsequence of the classified and
    repaired line trace, with retries influencing later classification
    through their force boundary but producing no output span. -/
theorem parseSpans_events (width : Nat) (lines : List InputLine) :
    parseSpans width lines =
      (spanEvents width lines (2 * lines.length) 0 0).map (List.filterMap SpanEvent.emitted) :=
  spanScan_events width lines _ _ _

end GoLean.Go.Doc.Comment
