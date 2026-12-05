import GoLean.Go.Doc.Comment.MarkdownPrinterText
import GoLean.Go.Doc.Comment.ListSpacing

namespace GoLean.Go.Doc.Comment

private abbrev Bytes := List (BitVec 8)

structure MarkdownBlockPrinter where
  config : Option DocLinkPrinter
  headingPrefix : Bytes
  scratch : MarkdownBuffer

structure MarkdownListItem where
  number : Bytes
  paragraphs : List (Option MarkdownText)

inductive MarkdownBlock where
  | paragraph (body : Option MarkdownText)
  | heading (body : Option MarkdownText) (id : Option Bytes)
  | code (body : Option Bytes)
  | list (items : Option (List (Option MarkdownListItem))) (forceBetween : Bool)
  | fallback (typeName : Bytes)

structure MarkdownBlockResult where
  panicked : Bool
  printer : Option MarkdownBlockPrinter
  output : Option MarkdownBuffer

private inductive MarkdownBlockWrite where
  | bytes (value : Bytes)
  | prefix
  | inline (body : MarkdownText)
  | headingID (id : Option Bytes)
  | panic

private def following (result : MarkdownBlockResult)
    (run : MarkdownBlockResult → MarkdownBlockResult) : MarkdownBlockResult :=
  if result.panicked then result else run result

private def writeBlockBytes (alias : Bool) (state : MarkdownBlockResult)
    (bytes : Bytes) : MarkdownBlockResult :=
  match state.output with
  | none => {state with panicked := true}
  | some out =>
    let next : MarkdownBuffer := ⟨out.bytes ++ bytes, false⟩
    {state with printer := if alias then state.printer.map (fun p => {p with scratch := next})
        else state.printer, output := some next}

private def blockWrite (alias : Bool) (state : MarkdownBlockResult) :
    MarkdownBlockWrite → MarkdownBlockResult
  | .bytes bytes => writeBlockBytes alias state bytes
  | .panic | .headingID none => {state with panicked := true}
  | .prefix =>
    match state.printer with
    | none => {state with panicked := true}
    | some p => writeBlockBytes alias state p.headingPrefix
  | .headingID (some id) =>
    if id.isEmpty then state else writeBlockBytes alias state ([32, 123, 35] ++ id ++ [125])
  | .inline body =>
    let mode := if alias then MarkdownTextOutput.scratch else .separate state.output
    let result := mdPrinterText (state.printer.map (·.config)) mode body
    ⟨result.panicked, (state.printer.bind fun p =>
      result.scratch.map (fun scratch => {p with scratch := scratch})), result.output⟩

private def blockWrites (alias : Bool) (state : MarkdownBlockResult)
    (ops : List MarkdownBlockWrite) : MarkdownBlockResult :=
  ops.foldl (fun running op => following running (fun s => blockWrite alias s op)) state

private def newline : MarkdownBlockWrite := .bytes [10]

private def codeLines (body : Bytes) : List Bytes :=
  if body.isEmpty then [] else
    let lines := body.splitOn 10
    if body.getLast? == some 10 then lines.dropLast else lines

private def codeWrites (line : Bytes) : List MarkdownBlockWrite :=
  if line.isEmpty then [newline] else [.bytes [9], .bytes line, newline]

private def paragraphWrites : Option MarkdownText → List MarkdownBlockWrite
  | none => [.panic]
  | some body => [.inline body, newline]

private def itemWrites : Option MarkdownListItem → List MarkdownBlockWrite
  | none => [.panic]
  | some item =>
    let marker := if item.number.isEmpty then [.bytes [32, 32, 45, 32]]
      else [.bytes [32], .bytes item.number, .bytes [46, 32]]
    marker ++ item.paragraphs.zipIdx.flatMap (fun (paragraph, index) =>
      (if index == 0 then [] else [.bytes [10, 32, 32, 32, 32]]) ++ paragraphWrites paragraph)

private def blockPlan : MarkdownBlock → List MarkdownBlockWrite
  | .fallback typeName => [.bytes (63 :: typeName)]
  | .paragraph body => paragraphWrites body
  | .heading none _ => [.prefix, .panic]
  | .heading (some body) id => [.prefix, .inline body, .headingID id, newline]
  | .code none => [.panic]
  | .code (some body) => (codeLines body).flatMap codeWrites
  | .list items force =>
    match listBlankBetween force (items.map (·.map (Option.map (·.paragraphs.length)))) with
    | none => [.panic]
    | some loose =>
      (items.getD []).zipIdx.flatMap fun (item, index) =>
        (if index > 0 && loose then [newline] else []) ++ itemWrites item

/-- Go 1.27.0, src/go/doc/comment/markdown.go:39–93. Preserve block
    write order and the latest inline scratch. The heading ID is the
    supplied outcome of the pinned headingID delegate; a nil result
    represents its panic. -/
def mdPrinterBlock (printer : Option MarkdownBlockPrinter) (output : MarkdownTextOutput)
    (block : MarkdownBlock) : MarkdownBlockResult :=
  match output with
  | .scratch => blockWrites true ⟨false, printer, printer.map (·.scratch)⟩ (blockPlan block)
  | .separate out => blockWrites false ⟨false, printer, out⟩ (blockPlan block)

private theorem blockWrites_append (alias : Bool) (state : MarkdownBlockResult)
    (first rest : List MarkdownBlockWrite) :
    blockWrites alias state (first ++ rest) =
      blockWrites alias (blockWrites alias state first) rest := List.foldl_append

theorem mdPrinterBlock_heading (p : MarkdownBlockPrinter) (out : MarkdownBuffer)
    (text : MarkdownText) (id : Option Bytes) :
    let rendered := mdPrinterText (some p.config)
      (.separate (some ⟨out.bytes ++ p.headingPrefix, false⟩)) text
    let printer := rendered.scratch.map (fun scratch => {p with scratch := scratch})
    mdPrinterBlock (some p) (.separate (some out)) (.heading (some text) id) =
      if rendered.panicked then ⟨true, printer, rendered.output⟩
      else match id with
      | none => ⟨true, printer, rendered.output⟩
      | some id =>
        let content := rendered.output.map (fun b =>
          ⟨b.bytes ++ (if id.isEmpty then [] else [32, 123, 35] ++ id ++ [125]) ++ [10], false⟩)
        ⟨content.isNone, printer, content⟩ := by
  simp only [mdPrinterBlock, blockPlan, blockWrites, List.foldl_cons, List.foldl_nil, following,
    Bool.false_eq_true, ↓reduceIte, blockWrite, writeBlockBytes, Option.bind_some, newline,
    Option.map_some]
  generalize h : mdPrinterText (some p.config)
    (.separate (some ⟨out.bytes ++ p.headingPrefix, false⟩)) text = result
  rcases result with ⟨failed, scratch, output⟩
  cases failed <;> cases output <;> cases id <;>
    simp [List.append_assoc]
  all_goals split <;> simp [List.append_assoc]

theorem mdPrinterBlock_code (p : Option MarkdownBlockPrinter) (out : MarkdownBuffer)
    (body : Bytes) :
    let lines := codeLines body
    let content := lines.flatMap fun line => if line.isEmpty then [10] else 9 :: line ++ [10]
    mdPrinterBlock p (.separate (some out)) (.code (some body)) =
      ⟨false, p, some ⟨out.bytes ++ content, lines.isEmpty && out.canUnreadByte⟩⟩ := by
  suffices general : ∀ (lines : List Bytes) (out : MarkdownBuffer),
      blockWrites false ⟨false, p, some out⟩ (lines.flatMap codeWrites) =
      ⟨false, p, some ⟨out.bytes ++ lines.flatMap (fun line =>
        if line.isEmpty then [10] else 9 :: line ++ [10]), lines.isEmpty && out.canUnreadByte⟩⟩ by
    exact general _ out
  intro lines
  induction lines with
  | nil => intro out; simp [blockWrites]
  | cons line rest ih =>
    intro out
    rw [List.flatMap_cons, blockWrites_append]
    cases line with
    | nil =>
      change blockWrites false ⟨false, p, some ⟨out.bytes ++ [10], false⟩⟩ _ = _
      rw [ih]
      simp [List.append_assoc]
    | cons h t =>
      change blockWrites false ⟨false, p, some ⟨out.bytes ++ [9] ++ (h :: t) ++ [10], false⟩⟩ _ = _
      rw [ih]
      simp [List.append_assoc]

theorem mdPrinterBlock_list (p : Option MarkdownBlockPrinter) (out : Option MarkdownBuffer)
    (items : List (Option MarkdownListItem)) (force : Bool) :
    mdPrinterBlock p (.separate out) (.list (some items) force) =
      match listBlankBetween force (some (items.map (Option.map (·.paragraphs.length)))) with
      | none => ⟨true, p, out⟩
      | some loose =>
        items.zipIdx.foldl (fun running (item, index) =>
          let separated := if index > 0 && loose then blockWrites false running [newline]
            else running
          blockWrites false separated (itemWrites item)) ⟨false, p, out⟩ := by
  have render (loose : Bool) (pairs : List (Option MarkdownListItem × Nat))
      (result : MarkdownBlockResult) :
      blockWrites false result
        (pairs.flatMap fun (item, index) =>
          (if index > 0 && loose then [newline] else []) ++ itemWrites item) =
      pairs.foldl (fun running (item, index) =>
        let separated := if index > 0 && loose then blockWrites false running [newline]
          else running
        blockWrites false separated (itemWrites item)) result := by
    induction pairs generalizing result with
    | nil => rfl
    | cons hd rest ih =>
      rcases hd with ⟨item, index⟩
      simp only [List.flatMap_cons, List.foldl_cons, blockWrites_append]
      rw [ih]
      split <;> rfl
  simp only [mdPrinterBlock, blockPlan, Option.map_some, Option.getD_some]
  split <;> first | rfl | exact render _ _ ⟨false, p, out⟩

theorem mdPrinterBlock_paragraph (p : MarkdownBlockPrinter) (out : Option MarkdownBuffer)
    (text : MarkdownText) :
    let rendered := mdPrinterText (some p.config) (.separate out) text
    let printer := rendered.scratch.map (fun scratch => {p with scratch := scratch})
    mdPrinterBlock (some p) (.separate out) (.paragraph (some text)) =
      if rendered.panicked then ⟨true, printer, rendered.output⟩
      else ⟨rendered.output.isNone, printer,
        rendered.output.map (fun b => ⟨b.bytes ++ [10], false⟩)⟩ := by
  simp only [mdPrinterBlock, blockPlan, paragraphWrites, blockWrites, List.foldl_cons, List.foldl_nil,
    following, Bool.false_eq_true, ↓reduceIte, blockWrite, writeBlockBytes, Option.bind_some, newline,
    Option.map_some]
  cases mdPrinterText (some p.config) (.separate out) text with
  | mk failed scratch output => cases failed <;> cases output <;> rfl

theorem mdPrinterBlock_fallback (p : Option MarkdownBlockPrinter) (out : Option MarkdownBuffer)
    (typeName : Bytes) :
    mdPrinterBlock p (.separate out) (.fallback typeName) =
      ⟨out.isNone, p, out.map (fun b => ⟨b.bytes ++ 63 :: typeName, false⟩)⟩ := by
  cases out <;> rfl

end GoLean.Go.Doc.Comment
