import GoLean.Go.Doc.Comment.Unindent
import GoLean.Go.Doc.Comment.ParseSpans
import GoLean.Go.Doc.Comment.ParseList
import GoLean.Go.Doc.Comment.ParseLinkedText

namespace GoLean.Go.Doc.Comment

private abbrev Bytes := DocNameBytes

structure ParserSettings where
  words : Option ParseTextWords
  packages : Option LookupPkgCallback
  symbols : Option (Bytes → Bytes → Except Unit Bool)

private inductive PlainBlock where
  | paragraph (body : Bytes)
  | heading (body : Bytes)
  | code (body : Bytes)
  | list (parsed : ParsedList)

private structure BlockPass where
  blocks : List PlainBlock := []
  definitions : Option ParagraphState := some ⟨some [], some [], 0⟩
  previousEnd : Nat := 0

private def preparedLines (input : Bytes) : List Bytes :=
  ((unindent (input.splitOn 10)).map (·.lines)).getD []

private def handleSpan (lines : List Bytes) (state : BlockPass)
    (span : ParsedSpan) : Except Unit BlockPass := do
  let body := (lines.drop span.start).take (span.stop - span.start)
  let line := body.headD []
  let emit := fun block definitions =>
    { blocks := state.blocks ++ block.toList, definitions, previousEnd := span.stop : BlockPass }
  match span.kind with
  | .paragraph =>
    let (result, definitions) := paragraph state.definitions body
    match result with
    | .plain text => pure (emit (some (.paragraph text)) definitions)
    | .linkDefinitions => pure (emit none definitions)
    | .panic => throw ()
  | .list =>
    let (result, definitions) := parseList state.definitions body (state.previousEnd < span.start)
    match result with
    | some list => pure (emit (some (.list list)) definitions)
    | none => throw ()
  | .heading => pure (emit (some (.heading (Strings.trimSpace (line.drop 1)))) state.definitions)
  | .oldHeading => pure (emit (some (.heading (Strings.trimSpace line))) state.definitions)
  | .code =>
    let body := ((unindent body).map (·.lines)).getD []
    pure (emit (some (.code (List.intercalate [10] (body ++ [[]])))) state.definitions)

private def parserForLinks (settings : ParserSettings) (state : BlockPass) : LinkedTextParser :=
  let entries := (state.definitions.bind (·.lookup)).getD []
  ⟨some (settings.words.getD []), ⟨some settings.packages, some (settings.symbols.getD (fun _ _ => .ok false))⟩,
    entries.map (fun (key, link) => (key, link.map (fun l => ⟨l.id, l.value.url⟩)))⟩

abbrev RenderedParagraph := Option (List LinkedTextNode)

structure ParserListItem where
  number : Bytes
  paragraphs : List RenderedParagraph

inductive ParserBlock where
  | paragraph (body : RenderedParagraph)
  | heading (body : Bytes)
  | code (body : Bytes)
  | list (items : List ParserListItem) (forceBefore forceBetween : Bool)

structure ParserDefinition where
  value : LinkDefinition
  used : Bool

structure ParserDocument where
  blocks : List ParserBlock
  definitions : List ParserDefinition

private def renderParagraph (width : Nat) (parser : LinkedTextParser)
    (used : List Nat) (body : Bytes) : Except Unit (RenderedParagraph × List Nat) := do
  let result := parseLinkedText width (some parser) body used
  return ((← result.nodes), result.used)

private def renderItem (width : Nat) (parser : LinkedTextParser) (used : List Nat)
    (item : ParsedListItem) : Except Unit (ParserListItem × List Nat) := do
  let (paragraphs, used) ← item.paragraphs.foldlM (fun (done, used) text => do
    let (body, used) ← renderParagraph width parser used text
    pure (done ++ [body], used)) ([], used)
  return (⟨item.number, paragraphs⟩, used)

private def renderBlock (width : Nat) (parser : LinkedTextParser) (used : List Nat) :
    PlainBlock → Except Unit (ParserBlock × List Nat)
  | .paragraph body => do
    let (body, used) ← renderParagraph width parser used body
    return (.paragraph body, used)
  | .heading body => pure (.heading body, used)
  | .code body => pure (.code body, used)
  | .list list => do
    let (items, used) ← list.items.foldlM (fun (done, used) item => do
      let (item, used) ← renderItem width parser used item
      pure (done ++ [item], used)) ([], used)
    return (.list items list.forceBlankBefore list.forceBlankBetween, used)

private def renderBlocks (width : Nat) (parser : LinkedTextParser) (blocks : List PlainBlock) :
    Except Unit (List ParserBlock × List Nat) :=
  blocks.foldlM (fun (done, used) block => do
    let (block, used) ← renderBlock width parser used block
    pure (done ++ [block], used)) ([], [])

private def renderDocument (width : Nat) (settings : ParserSettings) (state : BlockPass) :
    Except Unit ParserDocument := do
  let (blocks, used) ← renderBlocks width (parserForLinks settings state) state.blocks
  let definitions := (state.definitions.bind (·.definitions)).getD []
  return ⟨blocks, definitions.map (fun definition => ⟨definition.value, used.contains definition.id⟩)⟩

/-- Go 1.27.0, src/go/doc/comment/parse.go:284–338. Normalize lines,
    interpret all spans and collect definitions, then interpret the
    paragraph text in document order against the completed definition table. -/
def parserParse (width : Nat) (receiver : Option ParserSettings) (input : Bytes) :
    Except Unit ParserDocument := do
  let lines := preparedLines input
  let some settings := receiver | throw ()
  let some spans := parseSpans width lines | throw ()
  let first ← spans.foldlM (handleSpan lines) ({} : BlockPass)
  renderDocument width settings first

theorem parserParse_nil (width : Nat) (input : Bytes) :
    parserParse width none input = .error () := rfl

theorem parserParse_passes (width : Nat) (settings : ParserSettings) (input : Bytes) :
    let lines := preparedLines input
    parserParse width (some settings) input =
      match parseSpans width lines with
      | none => .error ()
      | some spans =>
        match spans.foldlM (handleSpan lines) ({} : BlockPass) with
        | .error () => .error ()
        | .ok first => renderDocument width settings first := by
  dsimp only
  cases scan : parseSpans width (preparedLines input) with
  | none => simp [parserParse, scan]; rfl
  | some spans =>
    cases pass : spans.foldlM (handleSpan (preparedLines input)) ({} : BlockPass) with
    | error err => cases err; simp [parserParse, scan, pass]; rfl
    | ok state => simp [parserParse, scan, pass]; rfl

private theorem renderedDefinitions (width : Nat) (settings : ParserSettings) (state : BlockPass)
    (document : ParserDocument) (success : renderDocument width settings state = .ok document) :
    document.definitions.map ParserDefinition.value =
      ((state.definitions.bind (·.definitions)).getD []).map LinkRef.value := by
  cases output : renderBlocks width (parserForLinks settings state) state.blocks with
  | error err =>
    cases err
    simp [renderDocument, output, bind, Except.bind] at success
  | ok pair =>
    rcases pair with ⟨blocks, used⟩
    simp [renderDocument, output, bind, Except.bind] at success
    cases success
    simp [List.map_map, Function.comp_def]

/-- Inline rendering may mark a definition used, but cannot reorder,
    remove, or change any definition collected by the first pass. -/
theorem parserParse_definitionOrder (width : Nat) (settings : ParserSettings) (input : Bytes)
    (spans : List ParsedSpan) (state : BlockPass) (document : ParserDocument)
    (scan : parseSpans width (preparedLines input) = some spans)
    (first : spans.foldlM (handleSpan (preparedLines input)) ({} : BlockPass) = .ok state)
    (success : parserParse width (some settings) input = .ok document) :
    document.definitions.map ParserDefinition.value =
      ((state.definitions.bind (·.definitions)).getD []).map LinkRef.value := by
  simp only [parserParse_passes, scan, first] at success
  exact renderedDefinitions width settings state document success

private def plainBlockShape : PlainBlock → Nat × Bytes
  | .paragraph _ => (0, [])
  | .heading body => (1, body)
  | .code body => (2, body)
  | .list _ => (3, [])

private def renderedBlockShape : ParserBlock → Nat × Bytes
  | .paragraph _ => (0, [])
  | .heading body => (1, body)
  | .code body => (2, body)
  | .list .. => (3, [])

private def inlineBodies : PlainBlock → List Bytes
  | .paragraph body => [body]
  | .list items => items.items.flatMap ParsedListItem.paragraphs
  | _ => []

private def usedAfter (width : Nat) (parser : LinkedTextParser) (used : List Nat)
    (body : Bytes) : List Nat :=
  (parseLinkedText width (some parser) body used).used

private theorem renderItem_usage (width : Nat) (parser : LinkedTextParser)
    (paragraphs : List Bytes) (initial : List RenderedParagraph × List Nat)
    (result : List RenderedParagraph × List Nat)
    (success : paragraphs.foldlM (fun (done, used) text => do
      let (body, used) ← renderParagraph width parser used text
      pure (done ++ [body], used)) initial = .ok result) :
    result.2 = paragraphs.foldl (usedAfter width parser) initial.2 := by
  induction paragraphs generalizing initial with
  | nil =>
    cases success
    rfl
  | cons text rest ih =>
    rw [List.foldlM_cons] at success
    rcases initial with ⟨prior, used⟩
    cases link : (parseLinkedText width (some parser) text used).nodes with
    | error err =>
      cases err
      simp [renderParagraph, link, bind, Except.bind] at success
    | ok nodes =>
      simp [renderParagraph, link, bind, Except.bind, pure, Pure.pure, Except.pure] at success
      simpa [usedAfter, List.foldl_cons] using ih _ success

private theorem renderItems_usage (width : Nat) (parser : LinkedTextParser)
    (items : List ParsedListItem) (initial result : List ParserListItem × List Nat)
    (success : items.foldlM (fun (done, used) item => do
      let (item, used) ← renderItem width parser used item
      pure (done ++ [item], used)) initial = .ok result) :
    result.2 = (items.flatMap ParsedListItem.paragraphs).foldl (usedAfter width parser) initial.2 := by
  induction items generalizing initial with
  | nil =>
    cases success
    rfl
  | cons item rest ih =>
    rw [List.foldlM_cons] at success
    rcases initial with ⟨prior, used⟩
    let pass := item.paragraphs.foldlM (fun (done, used) text => do
      let (body, used) ← renderParagraph width parser used text
      pure (done ++ [body], used)) ([], used)
    cases h : pass with
    | error err =>
      cases err
      have fail : renderItem width parser used item = .error () := by
        rw [renderItem]
        change (pass >>= _) = _
        rw [h]
        rfl
      simp [fail, bind, Except.bind] at success
    | ok pair =>
      rcases pair with ⟨paragraphs, following⟩
      have next : renderItem width parser used item =
          .ok (⟨item.number, paragraphs⟩, following) := by
        rw [renderItem]
        change (pass >>= _) = _
        rw [h]
        rfl
      simp [next, bind, Except.bind, pure, Pure.pure, Except.pure] at success
      have cursor := renderItem_usage width parser item.paragraphs ([], used) (paragraphs, following) h
      simpa [List.flatMap_cons, List.foldl_append, ← cursor] using ih _ success

private theorem renderBlock_observations (width : Nat) (parser : LinkedTextParser)
    (used : List Nat) (block : PlainBlock) (output : ParserBlock × List Nat)
    (success : renderBlock width parser used block = .ok output) :
    renderedBlockShape output.1 = plainBlockShape block ∧
      output.2 = (inlineBodies block).foldl (usedAfter width parser) used := by
  cases block with
  | heading body =>
    cases success
    exact ⟨rfl, rfl⟩
  | code body =>
    cases success
    exact ⟨rfl, rfl⟩
  | paragraph body =>
    cases h : (parseLinkedText width (some parser) body used).nodes with
    | error err =>
      cases err
      simp [renderBlock, renderParagraph, h, bind, Except.bind] at success
    | ok nodes =>
      simp [renderBlock, renderParagraph, h, bind, Except.bind,
        pure, Pure.pure, Except.pure] at success
      cases success
      exact ⟨rfl, rfl⟩
  | list list =>
    let pass := list.items.foldlM (fun (done, used) item => do
      let (item, used) ← renderItem width parser used item
      pure (done ++ [item], used)) ([], used)
    cases h : pass with
    | error err =>
      cases err
      rw [renderBlock] at success
      change (pass >>= _) = _ at success
      rw [h] at success
      contradiction
    | ok pair =>
      rcases pair with ⟨items, following⟩
      rw [renderBlock] at success
      change (pass >>= _) = _ at success
      rw [h] at success
      cases success
      exact ⟨rfl, renderItems_usage width parser list.items ([], used) (items, following) h⟩

private theorem renderSequence_observations (width : Nat) (parser : LinkedTextParser)
    (blocks : List PlainBlock) (initial result : List ParserBlock × List Nat)
    (success : blocks.foldlM (fun (done, used) block => do
      let (block, used) ← renderBlock width parser used block
      pure (done ++ [block], used)) initial = .ok result) :
    result.1.map renderedBlockShape =
      initial.1.map renderedBlockShape ++ blocks.map plainBlockShape ∧
    result.2 = (blocks.flatMap inlineBodies).foldl (usedAfter width parser) initial.2 := by
  induction blocks generalizing initial with
  | nil =>
    cases success
    simp
  | cons block rest ih =>
    rw [List.foldlM_cons] at success
    rcases initial with ⟨prior, used⟩
    cases h : renderBlock width parser used block with
    | error err =>
      cases err
      simp [h, bind, Except.bind] at success
    | ok output =>
      rcases output with ⟨block', following⟩
      simp [h, bind, Except.bind, pure, Pure.pure, Except.pure] at success
      obtain ⟨shape, cursor⟩ := renderBlock_observations width parser used block (block', following) h
      obtain ⟨shapes, usage⟩ := ih _ success
      constructor
      · simpa [List.map_append, shape, List.append_assoc] using shapes
      · simpa [List.flatMap_cons, List.foldl_append, ← cursor] using usage

/-- A successful second pass preserves block kinds and the complete raw
    heading and code text. A definition is marked exactly when its identity
    is in the usage cursor after visiting all inline bodies in source order. -/
theorem parserParse_observations (width : Nat) (settings : ParserSettings) (input : Bytes)
    (spans : List ParsedSpan) (state : BlockPass) (document : ParserDocument)
    (scan : parseSpans width (preparedLines input) = some spans)
    (first : spans.foldlM (handleSpan (preparedLines input)) ({} : BlockPass) = .ok state)
    (success : parserParse width (some settings) input = .ok document) :
    let parser := parserForLinks settings state
    let used := (state.blocks.flatMap inlineBodies).foldl (usedAfter width parser) []
    document.blocks.map renderedBlockShape = state.blocks.map plainBlockShape ∧
      document.definitions.map (fun d => (d.value, d.used)) =
        ((state.definitions.bind (·.definitions)).getD []).map (fun d =>
          (d.value, used.contains d.id)) := by
  simp only [parserParse_passes, scan, first] at success
  cases output : renderBlocks width (parserForLinks settings state) state.blocks with
  | error err =>
    cases err
    simp [renderDocument, output, bind, Except.bind] at success
  | ok pair =>
    rcases pair with ⟨blocks, used⟩
    simp [renderDocument, output, bind, Except.bind] at success
    cases success
    obtain ⟨shapes, tracked⟩ := renderSequence_observations width (parserForLinks settings state)
      state.blocks ([], []) (blocks, used) output
    change used = (state.blocks.flatMap inlineBodies).foldl
      (usedAfter width (parserForLinks settings state)) [] at tracked
    exact ⟨by simpa using shapes, by simp [List.map_map, Function.comp_def, tracked]⟩

end GoLean.Go.Doc.Comment
