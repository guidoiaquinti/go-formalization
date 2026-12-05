import GoLean.Go.Doc.Comment.ListMarker
import GoLean.Go.Doc.Comment.Paragraph

namespace GoLean.Go.Doc.Comment

private abbrev Bytes := List (BitVec 8)

structure ParsedListItem where
  number : Bytes
  paragraphs : List Bytes

structure ParsedList where
  items : List ParsedListItem
  forceBlankBefore : Bool
  forceBlankBetween : Bool

private structure ListLine where
  marker : Option Bytes
  body : Bytes

private def prepareListLine (numbered : Bool) (line : Bytes) : ListLine :=
  match listMarker line with
  | some (number, after) =>
    if (!number.isEmpty) == numbered then ⟨some number, Strings.trimSpace after⟩
    else ⟨none, Strings.trimSpace line⟩
  | none => ⟨none, Strings.trimSpace line⟩

private structure RawItem where
  number : Bytes
  groups : List (List Bytes)

private structure Layout where
  completed : List RawItem := []
  current : Option RawItem := none
  text : List Bytes := []
  blank : Bool := false

private def flushLayout (state : Layout) : Layout :=
  {state with text := [], current := state.current.map fun item =>
    if state.text.isEmpty then item else {item with groups := item.groups ++ [state.text]}}

private def finishItem (state : Layout) : Layout :=
  let state := flushLayout state
  {state with completed := state.completed ++ state.current.toList, current := none}

private def layoutLine (state : Layout) (line : ListLine) : Layout :=
  let state := match line.marker with
    | none => state
    | some number => {finishItem state with current := some ⟨number, []⟩}
  if line.body.isEmpty then {flushLayout state with blank := true}
  else {state with text := state.text ++ [line.body]}

private def buildParagraphs (state : Option ParagraphState) :
    List (List Bytes) → Option (List Bytes) × Option ParagraphState
  | [] => (some [], state)
  | lines :: rest =>
    let (result, state) := paragraph state lines
    match result with
    | .panic => (none, state)
    | .linkDefinitions => buildParagraphs state rest
    | .plain body =>
      let (tail, state) := buildParagraphs state rest
      (tail.map (body :: ·), state)

private def buildListItems (state : Option ParagraphState) :
    List RawItem → Option (List ParsedListItem) × Option ParagraphState
  | [] => (some [], state)
  | item :: rest =>
    let (paragraphs, state) := buildParagraphs state item.groups
    match paragraphs with
    | none => (none, state)
    | some paragraphs =>
      let (tail, state) := buildListItems state rest
      (tail.map (⟨item.number, paragraphs⟩ :: ·), state)

private def listLines (first : Bytes) (lines : List Bytes) : List ListLine :=
  let numbered := ((listMarker first).map Prod.fst).any (fun number => !number.isEmpty)
  lines.map (prepareListLine numbered)

/-- Go 1.27.0, src/go/doc/comment/parse.go:696–731. Layout records the
    paragraph flushes in source order. The second pass executes those
    flushes, retaining paragraph state even when a flush panics.
    Empty flushes are omitted because paragraph [] returns nil with no effects. -/
def parseList (state : Option ParagraphState) (lines : List Bytes) (forceBefore : Bool) :
    Option ParsedList × Option ParagraphState :=
  match lines with
  | [] => (none, state)
  | first :: rest =>
    let layout := finishItem ((listLines first (first :: rest)).foldl layoutLine {})
    let (items, state) := buildListItems state layout.completed
    (items.map (fun items => ⟨items, forceBefore, layout.blank⟩), state)

private def Layout.numbers (state : Layout) : List Bytes :=
  state.completed.map RawItem.number ++ state.current.toList.map RawItem.number

private theorem flush_numbers (state : Layout) :
    (flushLayout state).numbers = state.numbers := by
  rcases state with ⟨completed, current, text, blank⟩
  cases current <;> cases text <;> rfl

private theorem finish_numbers (state : Layout) :
    (finishItem state).completed.map RawItem.number = state.numbers := by
  exact Eq.trans List.map_append (flush_numbers state)

private theorem layoutLine_numbers (state : Layout) (line : ListLine) :
    (layoutLine state line).numbers = state.numbers ++ line.marker.toList := by
  cases marker : line.marker with
  | none =>
    cases empty : line.body.isEmpty with
    | false => simp [layoutLine, marker, empty, Layout.numbers]
    | true =>
      simp only [layoutLine, marker, empty, ite_true, Option.toList_none, List.append_nil]
      exact flush_numbers state
  | some number =>
    let next : Layout := {finishItem state with current := some ⟨number, []⟩}
    have numbers : next.numbers = state.numbers ++ [number] := by
      simp [next, Layout.numbers, finish_numbers state]
    cases empty : line.body.isEmpty with
    | false =>
      simp only [layoutLine, marker, empty, Bool.false_eq_true, ite_false, Option.toList_some]
      exact numbers
    | true =>
      simp only [layoutLine, marker, empty, ite_true, Option.toList_some]
      exact (flush_numbers next).trans numbers

private theorem layoutLine_blank (state : Layout) (line : ListLine) :
    (layoutLine state line).blank = (state.blank || line.body.isEmpty) := by
  cases marker : line.marker <;> cases empty : line.body.isEmpty <;>
    simp [layoutLine, marker, empty, finishItem, flushLayout]

private theorem layout_specs (lines : List ListLine) (state : Layout) :
    (lines.foldl layoutLine state).numbers =
      state.numbers ++ lines.filterMap ListLine.marker ∧
    (lines.foldl layoutLine state).blank =
      (state.blank || lines.any (List.isEmpty ∘ ListLine.body)) := by
  induction lines generalizing state with
  | nil => simp
  | cons line rest ih =>
    rw [List.foldl_cons, (ih _).1, (ih _).2, layoutLine_numbers, layoutLine_blank]
    cases marker : line.marker <;> simp [marker, List.append_assoc, Bool.or_assoc]

private theorem buildListItems_numbers (state : Option ParagraphState) (input : List RawItem)
    (items : List ParsedListItem) (built : (buildListItems state input).1 = some items) :
    items.map ParsedListItem.number = input.map RawItem.number := by
  induction input generalizing state items with
  | nil => simp [buildListItems] at built; simp [← built]
  | cons item rest ih =>
    cases h : buildParagraphs state item.groups with
    | mk result next =>
      cases result with
      | none => simp [buildListItems, h] at built
      | some paragraphs =>
        cases htail : buildListItems next rest with
        | mk output final =>
          cases output with
          | none => simp [buildListItems, h, htail] at built
          | some tail =>
            have same : ⟨item.number, paragraphs⟩ :: tail = items := by
              simpa [buildListItems, h, htail] using built
            subst items
            have restNumbers := ih next tail (by simp [htail])
            simp [restNumbers]

theorem parseList_empty (state : Option ParagraphState) (forceBefore : Bool) :
    parseList state [] forceBefore = (none, state) := rfl

/-- A successful list preserves the flag supplied by the caller, has one
    item for each matching marker (in order), and marks blank separation
    exactly when a line is blank after removing any matching marker. -/
theorem parseList_structure (state : Option ParagraphState) (first : Bytes) (rest : List Bytes)
    (forceBefore : Bool) (result : ParsedList)
    (success : (parseList state (first :: rest) forceBefore).1 = some result) :
    let lines := listLines first (first :: rest)
    result.forceBlankBefore = forceBefore ∧
    result.forceBlankBetween = lines.any (List.isEmpty ∘ ListLine.body) ∧
    result.items.map ParsedListItem.number = lines.filterMap ListLine.marker := by
  let lines := listLines first (first :: rest)
  let scanned := lines.foldl layoutLine {}
  let layout := finishItem scanned
  cases h : buildListItems state layout.completed with
  | mk built final =>
    change (Option.map (fun items => ⟨items, forceBefore, layout.blank⟩)
      (buildListItems state layout.completed).1) = some result at success
    rw [h] at success
    cases built with
    | none => contradiction
    | some items =>
      have equal : (⟨items, forceBefore, layout.blank⟩ : ParsedList) = result :=
        Option.some.inj success
      subst result
      have ⟨numbers, blank⟩ := layout_specs lines {}
      have itemNumbers := buildListItems_numbers state layout.completed items (by simp [h])
      change forceBefore = forceBefore ∧ layout.blank = _ ∧ items.map ParsedListItem.number = _
      refine ⟨rfl, ?_, ?_⟩
      · simpa [layout, finishItem, flushLayout, scanned] using blank
      · rw [itemNumbers]
        change (finishItem scanned).completed.map RawItem.number = _
        rw [finish_numbers]
        simpa [Layout.numbers, scanned] using numbers

private def paragraphText (lines : List Bytes) : Bytes :=
  (List.intersperse [10] lines).flatten

private def allPlain (item : RawItem) : Prop :=
  ∀ group ∈ item.groups, ∃ line ∈ group, parseLink line = none

private theorem buildParagraphs_plain (state : Option ParagraphState) (groups : List (List Bytes))
    (plain : ∀ group ∈ groups, ∃ line ∈ group, parseLink line = none) :
    buildParagraphs state groups = (some (groups.map paragraphText), state) := by
  induction groups with
  | nil => rfl
  | cons group rest ih =>
    have parsed := paragraph_fallback state group (plain group (by simp))
    change paragraph state group = (.plain (paragraphText group), state) at parsed
    have tail := ih (fun lines member => plain lines (by simp [member]))
    simp [buildParagraphs, parsed, tail]

private def plainItem (item : RawItem) : ParsedListItem :=
  ⟨item.number, item.groups.map paragraphText⟩

private theorem buildListItems_plain (state : Option ParagraphState) (items : List RawItem)
    (plain : ∀ item ∈ items, allPlain item) :
    buildListItems state items = (some (items.map plainItem), state) := by
  induction items with
  | nil => rfl
  | cons item rest ih =>
    have built := buildParagraphs_plain state item.groups (plain item (by simp))
    have tail := ih (fun item member => plain item (by simp [member]))
    simp [buildListItems, built, tail, plainItem]

/-- For any layout with no all-definition paragraph group, return exactly
    its ordinary paragraphs, preserving the state even for a nil receiver. -/
theorem parseList_plain (state : Option ParagraphState) (first : Bytes) (rest : List Bytes)
    (forceBefore : Bool)
    (plain : ∀ item ∈ (finishItem ((listLines first (first :: rest)).foldl layoutLine {})).completed,
      allPlain item) :
    parseList state (first :: rest) forceBefore =
      let layout := finishItem ((listLines first (first :: rest)).foldl layoutLine {})
      (some ⟨layout.completed.map plainItem, forceBefore, layout.blank⟩, state) := by
  simp [parseList, buildListItems_plain _ _ plain]

/-- Execute each paragraph flush in order and retain the state returned
    by the first panic. A later group cannot change that state. -/
private def runFlushes (state : Option ParagraphState) :
    List (List Bytes) → Bool × Option ParagraphState
  | [] => (false, state)
  | lines :: rest =>
    let (result, updated) := paragraph state lines
    match result with
    | .panic => (true, updated)
    | _ => runFlushes updated rest

private theorem runFlushes_append (state : Option ParagraphState)
    (first later : List (List Bytes)) :
    runFlushes state (first ++ later) =
      let (failed, updated) := runFlushes state first
      if failed then (true, updated) else runFlushes updated later := by
  induction first generalizing state with
  | nil => rfl
  | cons lines rest ih =>
    cases h : paragraph state lines with
    | mk outcome updated =>
      cases outcome <;> simp only [List.cons_append, runFlushes, h, ih] <;> rfl

private theorem buildParagraphs_effects (state : Option ParagraphState) (groups : List (List Bytes)) :
    ((buildParagraphs state groups).1.isNone, (buildParagraphs state groups).2) =
      runFlushes state groups := by
  induction groups generalizing state with
  | nil => rfl
  | cons lines rest ih =>
    cases h : paragraph state lines with
    | mk outcome updated =>
      cases outcome with
      | panic => simp [buildParagraphs, runFlushes, h]
      | linkDefinitions => simpa [buildParagraphs, runFlushes, h] using ih updated
      | plain body =>
        cases next : buildParagraphs updated rest with
        | mk output after =>
          cases output <;> simpa [buildParagraphs, runFlushes, h, next] using ih updated

private theorem buildListItems_effects (state : Option ParagraphState) (items : List RawItem) :
    ((buildListItems state items).1.isNone, (buildListItems state items).2) =
      runFlushes state (items.flatMap RawItem.groups) := by
  induction items generalizing state with
  | nil => rfl
  | cons item rest ih =>
    have effects := buildParagraphs_effects state item.groups
    rw [List.flatMap_cons, runFlushes_append, ← effects]
    cases first : buildParagraphs state item.groups with
    | mk output updated =>
      cases output with
      | none => simp [buildListItems, first]
      | some paragraphs =>
        cases next : buildListItems updated rest with
        | mk remaining after =>
          cases remaining <;> simpa [buildListItems, first, next] using ih updated

/-- State changes in a list are exactly the ordered paragraph flushes,
    including link-definition appends, first-definition lookup bindings,
    and any effect committed by a flush before it panics. -/
theorem parseList_effects (state : Option ParagraphState) (first : Bytes) (rest : List Bytes)
    (forceBefore : Bool) :
    let groups := (finishItem ((listLines first (first :: rest)).foldl layoutLine {})).completed
      |>.flatMap RawItem.groups
    ((parseList state (first :: rest) forceBefore).1.isNone,
      (parseList state (first :: rest) forceBefore).2) = runFlushes state groups := by
  let layout := finishItem ((listLines first (first :: rest)).foldl layoutLine {})
  have effects := buildListItems_effects state layout.completed
  cases h : buildListItems state layout.completed with
  | mk items updated =>
    simp only [layout] at h effects
    cases items <;> simpa [parseList, h] using effects

theorem parseList_firstPanic (state updated retained : Option ParagraphState)
    (first : Bytes) (rest : List Bytes) (forceBefore : Bool)
    (earlier later : List (List Bytes)) (failed : List Bytes)
    (groups : ((finishItem ((listLines first (first :: rest)).foldl layoutLine {})).completed
      |>.flatMap RawItem.groups) = earlier ++ failed :: later)
    (before : runFlushes state earlier = (false, updated))
    (panic : paragraph updated failed = (.panic, retained)) :
    parseList state (first :: rest) forceBefore = (none, retained) := by
  have effects := parseList_effects state first rest forceBefore
  simp only [groups, runFlushes_append, before, runFlushes, panic] at effects
  cases result : parseList state (first :: rest) forceBefore with
  | mk output after =>
    cases output <;> simp_all

end GoLean.Go.Doc.Comment
