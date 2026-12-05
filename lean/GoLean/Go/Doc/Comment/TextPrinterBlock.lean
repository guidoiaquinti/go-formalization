import GoLean.Go.Doc.Comment.TextPrinterText
import GoLean.Go.Doc.Comment.ListSpacing

namespace GoLean.Go.Doc.Comment

private abbrev Bytes := List UInt8

structure PlainBlockPrinter where
  base : PlainTextPrinter
  codePrefix : Bytes

structure PlainListItem where
  number : Bytes
  paragraphs : List (Option HeadingText)

inductive PlainPrinterBlock where
  | paragraph (body : Option HeadingText)
  | heading (body : Option HeadingText)
  | code (body : Option Bytes)
  | list (items : Option (List (Option PlainListItem))) (forceBetween : Bool)
  | ignored

structure PlainBlockResult where
  panicked : Bool
  printer : Option PlainBlockPrinter
  output : Option Bytes

private def following (result : PlainBlockResult) (run : PlainBlockResult → PlainBlockResult) :
    PlainBlockResult :=
  if result.panicked then result else run result

private def writeBlock (state : PlainBlockResult) (bytes : Bytes) : PlainBlockResult :=
  {state with panicked := state.output.isNone, output := state.output.map (· ++ bytes)}

private def blockNewline (state : PlainBlockResult) : PlainBlockResult :=
  {state with panicked := state.output.isNone, output := writeNL state.output}

private def blockPrefix (state : PlainBlockResult) (bytes : Bytes) : PlainBlockResult :=
  match state.printer with
  | none => {state with panicked := true}
  | some p => writeBlock state (p.base.linePrefix ++ bytes)

private def blockText (state : PlainBlockResult) (indent : Bytes)
    (body : Option HeadingText) : PlainBlockResult :=
  match body with
  | none => {state with panicked := true}
  | some body =>
    let printed := textPrinterText (state.printer.map PlainBlockPrinter.base) state.output indent body
    ⟨printed.panicked, (state.printer.bind fun old =>
       printed.printer.map (fun p => {old with base := p})), printed.output⟩

private def codeLines (body : Bytes) : List Bytes :=
  if body.isEmpty then [] else
    let lines := body.splitOn 10
    if body.getLast? == some 10 then lines.dropLast else lines

private def codeLine (state : PlainBlockResult) (line : Bytes) : PlainBlockResult :=
  following state fun state =>
    if line.isEmpty then blockNewline state
    else
      match state.printer with
      | none => {state with panicked := true}
      | some p => following (writeBlock state (p.codePrefix ++ line)) blockNewline

private def fourSpaces : Bytes := [32, 32, 32, 32]

private def listParagraphs : List (Option HeadingText) → Bool → PlainBlockResult → PlainBlockResult
  | [], _, state => state
  | paragraph :: rest, first, state =>
    following state fun state =>
      let state := if first then state else
        following (blockNewline state) (fun state => blockPrefix state fourSpaces)
      let state := following state (fun state => blockText state fourSpaces paragraph)
      listParagraphs rest false state

private def listItems (loose : Bool) : List (Option PlainListItem) → Bool → PlainBlockResult → PlainBlockResult
  | [], _, state => state
  | item :: rest, first, state =>
    following state fun state =>
      let state := if !first && loose then following (blockPrefix state []) blockNewline else state
      let state := following state (fun state => blockPrefix state [32])
      following state fun state =>
        match item with
        | none => {state with panicked := true}
        | some item =>
          let marker := if item.number.isEmpty then [32, 45, 32] else item.number ++ [46, 32]
          listItems loose rest false (listParagraphs item.paragraphs true (writeBlock state marker))

/-- Go 1.27.0, src/go/doc/comment/text.go:82–135. Write block syntax to
    the existing buffer and delegate inline wrapping to textPrinter.text.
    The input distinguishes a nil interface from a typed nil block. -/
def textPrinterBlock (printer : Option PlainBlockPrinter) (output : Option Bytes)
    (block : PlainPrinterBlock) : PlainBlockResult :=
  let state : PlainBlockResult := ⟨false, printer, output⟩
  match block with
  | .ignored => writeBlock state [63, 60, 110, 105, 108, 62, 10]
  | .paragraph body => following (blockPrefix state []) (fun state => blockText state [] body)
  | .heading body => following (blockPrefix state [35, 32]) (fun state => blockText state [] body)
  | .code none => {state with panicked := true}
  | .code (some body) => (codeLines body).foldl codeLine state
  | .list items force =>
    let spacing := listBlankBetween force (items.map (·.map (Option.map (·.paragraphs.length))))
    match spacing with
    | none => {state with panicked := true}
    | some loose => listItems loose (items.getD []) true state

theorem textPrinterBlock_inline (p : PlainBlockPrinter) (output : Bytes) (body : HeadingText) (heading : Bool) :
    let marker : Bytes := if heading then [35, 32] else []
    let rendered := textPrinterText (some p.base) (some (output ++ p.base.linePrefix ++ marker)) [] body
    textPrinterBlock (some p) (some output)
      (if heading then .heading (some body) else .paragraph (some body)) =
      ⟨rendered.panicked, rendered.printer.map (fun base => {p with base}), rendered.output⟩ := by
  cases heading <;> simp [textPrinterBlock, following, blockPrefix, writeBlock, blockText, List.append_assoc]

theorem textPrinterBlock_nilInline (p : PlainBlockPrinter) (output : Bytes) (heading : Bool) :
    let marker : Bytes := if heading then [35, 32] else []
    textPrinterBlock (some p) (some output) (if heading then .heading none else .paragraph none) =
      ⟨true, some p, some (output ++ p.base.linePrefix ++ marker)⟩ := by
  cases heading <;> simp [textPrinterBlock, following, blockPrefix, writeBlock, blockText, List.append_assoc]

/-- Code emits no prefix on an empty line, otherwise the code prefix is
    inserted before newline trimming. Scratch is left untouched. -/
theorem textPrinterBlock_codeLines (p : PlainBlockPrinter) (output body : Bytes) :
    textPrinterBlock (some p) (some output) (.code (some body)) =
      ⟨false, some p, (codeLines body).foldl (fun running line =>
        writeNL (running.map (fun bytes =>
          bytes ++ (if line.isEmpty then [] else p.codePrefix ++ line)))) (some output)⟩ := by
  have render (lines : List Bytes) (out : Bytes) :
      lines.foldl codeLine ⟨false, some p, some out⟩ =
        ⟨false, some p, lines.foldl (fun running line =>
          writeNL (running.map (fun bytes =>
            bytes ++ (if line.isEmpty then [] else p.codePrefix ++ line)))) (some out)⟩ := by
    induction lines generalizing out with
    | nil => rfl
    | cons line rest ih =>
      by_cases empty : line = [] <;>
        simp [codeLine, following, blockNewline, writeBlock, empty, writeNL, ih]
  exact render (codeLines body) output

/-- The first item starts with its marker regardless of list looseness.
    Subsequent paragraphs use the four-space continuation in listParagraphs. -/
theorem textPrinterBlock_singleItem (p : PlainBlockPrinter) (output : Bytes)
    (item : PlainListItem) (force : Bool) :
    let marker : Bytes := if item.number.isEmpty then [32, 45, 32] else item.number ++ [46, 32]
    textPrinterBlock (some p) (some output) (.list (some [some item]) force) =
      listParagraphs item.paragraphs true ⟨false, some p,
        some (output ++ p.base.linePrefix ++ [32] ++ marker)⟩ := by
  have spacing : listBlankBetween force (some [some item.paragraphs.length]) =
      some (force || item.paragraphs.length != 1) := by
    generalize item.paragraphs.length = n
    cases force with
    | true => rfl
    | false =>
      cases n with
      | zero => rfl
      | succ n => cases n <;> rfl
  simp [textPrinterBlock, spacing, listItems, following, blockPrefix, writeBlock, List.append_assoc]

private inductive PlainListAction where
  | prefixBytes (bytes : Bytes)
  | bytes (bytes : Bytes)
  | newline
  | text (body : HeadingText)
  | reject

private def actionStep (state : PlainBlockResult) (action : PlainListAction) : PlainBlockResult :=
  following state fun state =>
    match action with
    | .prefixBytes bytes => blockPrefix state bytes
    | .bytes bytes => writeBlock state bytes
    | .newline => blockNewline state
    | .text body => blockText state fourSpaces (some body)
    | .reject => {state with panicked := true}

private def paragraphActions : List (Option HeadingText) → Bool → List PlainListAction
  | [], _ => []
  | body :: rest, first =>
    (if first then [] else [.newline, .prefixBytes fourSpaces]) ++
      [body.elim .reject .text] ++ paragraphActions rest false

private def itemActions (loose : Bool) : List (Option PlainListItem) → Bool → List PlainListAction
  | [], _ => []
  | item :: rest, first =>
    (if !first && loose then [.prefixBytes [], .newline] else []) ++ [.prefixBytes [32]] ++
      (match item with
      | none => [.reject]
      | some item =>
        [.bytes (if item.number.isEmpty then [32, 45, 32] else item.number ++ [46, 32])] ++
          paragraphActions item.paragraphs true) ++ itemActions loose rest false

private theorem actionsStopped (actions : List PlainListAction) (state : PlainBlockResult)
    (failed : state.panicked = true) :
    actions.foldl actionStep state = state := by
  induction actions with
  | nil => rfl
  | cons action rest ih => simpa [List.foldl_cons, actionStep, following, failed] using ih

private theorem listParagraphs_actions (paragraphs : List (Option HeadingText)) (first : Bool)
    (state : PlainBlockResult) :
    listParagraphs paragraphs first state = (paragraphActions paragraphs first).foldl actionStep state := by
  induction paragraphs generalizing first state with
  | nil => rfl
  | cons paragraph rest ih =>
    cases h : state.panicked with
    | true => simp [listParagraphs, following, h, actionsStopped _ _ h]
    | false =>
      cases first <;> cases paragraph <;>
        simp [listParagraphs, paragraphActions, List.foldl_cons,
          actionStep, following, h, ih] <;> rfl

private theorem listItems_actions (loose : Bool) (items : List (Option PlainListItem)) (first : Bool)
    (state : PlainBlockResult) :
    listItems loose items first state = (itemActions loose items first).foldl actionStep state := by
  induction items generalizing first state with
  | nil => rfl
  | cons item rest ih =>
    cases h : state.panicked with
    | true => simp [listItems, following, h, actionsStopped _ _ h]
    | false =>
      cases first <;> cases loose <;> cases item <;>
        simp [listItems, itemActions, List.foldl_append, List.foldl_cons, actionStep,
          following, h, listParagraphs_actions, ih] <;> try rfl
      all_goals repeat' (first | split | simp_all [actionsStopped])

/-- Every inter-item separator and continuation prefix is scheduled in
    source order. The action fold stops making writes once any write,
    renderer, or malformed item panics. A spacing panic writes nothing. -/
theorem textPrinterBlock_listActions (printer : Option PlainBlockPrinter) (out : Option Bytes)
    (items : Option (List (Option PlainListItem))) (force : Bool) :
    let start : PlainBlockResult := ⟨false, printer, out⟩
    textPrinterBlock printer out (.list items force) =
      match listBlankBetween force (items.map (·.map (Option.map (·.paragraphs.length)))) with
      | none => {start with panicked := true}
      | some loose => (itemActions loose (items.getD []) true).foldl actionStep start := by
  simp only [textPrinterBlock]
  split <;> simp [listItems_actions]

theorem textPrinterBlock_nilItem (p : PlainBlockPrinter) (out : Bytes)
    (rest : List (Option PlainListItem)) :
    textPrinterBlock (some p) (some out) (.list (some (none :: rest)) true) =
      ⟨true, some p, some (out ++ p.base.linePrefix ++ [32])⟩ := by
  rw [textPrinterBlock_listActions]
  simp [listBlankBetween, itemActions, List.foldl_cons, actionStep, following,
    blockPrefix, writeBlock, List.append_assoc]
  exact actionsStopped _ _ rfl

end GoLean.Go.Doc.Comment
