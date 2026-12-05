import GoLean.Go.Doc.Comment.CommentPrinterText
import GoLean.Go.Doc.Comment.ListSpacing

namespace GoLean.Go.Doc.Comment

private abbrev Bytes := List UInt8

structure CommentListItem where
  number : Bytes
  paragraphs : List (Option CommentText)

inductive CommentBlock where
  | paragraph (body : Option CommentText)
  | heading (body : Option CommentText)
  | code (body : Option Bytes)
  | list (items : Option (List (Option CommentListItem))) (forceBetween : Bool)
  | fallback (typeName : Bytes)

private inductive BlockWrite where
  | bytes (value : Bytes)
  | inline (padding : Bytes) (body : CommentText)
  | panic

private def following (result : CommentTextResult) (run : Option IndentBuffer → CommentTextResult) :
    CommentTextResult :=
  if result.panicked then result else run result.buffer

private def blockWrites (present : Bool) (out : Option IndentBuffer) :
    List BlockWrite → CommentTextResult
  | [] => ⟨false, out⟩
  | .panic :: _ => ⟨true, out⟩
  | .bytes bytes :: rest =>
    match out with
    | none => ⟨true, none⟩
    | some b => blockWrites present (some ⟨b.content ++ bytes, false⟩) rest
  | .inline padding body :: rest =>
    following (commentPrinterText present out padding body) (fun next =>
      blockWrites present next rest)

private def newline : BlockWrite := .bytes [10]
private def indentation : Bytes := [32, 32, 32, 32]

private def inlineLine (padding : Bytes) : Option CommentText → List BlockWrite
  | none => [.panic]
  | some body => [.inline padding body, newline]

private def codeLines (body : Bytes) : List Bytes :=
  if body.isEmpty then [] else
    let lines := body.splitOn 10
    if body.getLast? == some 10 then lines.dropLast else lines

private def codeLineWrites (line : Bytes) : List BlockWrite :=
  if line.isEmpty then [newline] else [.bytes [9], .bytes line, newline]

private def listParagraphWrites (first : Bool) (paragraph : Option CommentText) : List BlockWrite :=
  (if first then [] else [.bytes (10 :: indentation)]) ++ inlineLine indentation paragraph

private def itemWrites (item : Option CommentListItem) : List BlockWrite :=
  .bytes [32] :: (match item with
    | none => [.panic]
    | some item =>
      let marker := if item.number.isEmpty then [.bytes [32, 45, 32]]
        else [.bytes item.number, .bytes [46, 32]]
      marker ++ (item.paragraphs.zipIdx.flatMap fun (paragraph, index) =>
        listParagraphWrites (index == 0) paragraph))

private def blockPlan : CommentBlock → List BlockWrite
  | .fallback typeName => [.bytes (63 :: typeName)]
  | .paragraph body => inlineLine [] body
  | .heading body => .bytes [35, 32] :: inlineLine [] body
  | .code none => [.panic]
  | .code (some body) => (codeLines body).flatMap codeLineWrites
  | .list items force =>
    match listBlankBetween force (items.map (·.map (Option.map (·.paragraphs.length)))) with
    | none => [.panic]
    | some loose =>
      (items.getD []).zipIdx.flatMap fun (item, index) =>
        (if index > 0 && loose then [newline] else []) ++ itemWrites item

/-- Go 1.27.0, src/go/doc/comment/print.go:201–250. Writes to the
    caller's existing buffer and retains all successful writes before
    panic. Uses the pinned list spacing and comment inline models. -/
def commentPrinterBlock (present : Bool) (out : Option IndentBuffer)
    (block : CommentBlock) : CommentTextResult :=
  blockWrites present out (blockPlan block)

private theorem writes_append (present : Bool) (out : Option IndentBuffer)
    (first rest : List BlockWrite) :
    blockWrites present out (first ++ rest) =
      following (blockWrites present out first) (fun next => blockWrites present next rest) := by
  induction first generalizing out with
  | nil => rfl
  | cons w tail ih =>
    cases w with
    | panic => rfl
    | bytes => cases out <;> simp only [List.cons_append, blockWrites, following,
        ↓reduceIte] <;> try exact ih _
    | inline padding body =>
      cases h : commentPrinterText present out padding body with
      | mk failed buffer =>
        cases failed <;> simp [List.cons_append, blockWrites, following, h, ih]

theorem commentPrinterBlock_inline (present : Bool) (out : IndentBuffer) (body : CommentText)
    (heading : Bool) :
    let start := if heading then ⟨out.content ++ [35, 32], false⟩ else out
    let text := commentPrinterText present (some start) [] body
    commentPrinterBlock present (some out)
      (if heading then .heading (some body) else .paragraph (some body)) =
      if text.panicked then text else
        ⟨text.buffer.isNone, text.buffer.map (fun b => ⟨b.content ++ [10], false⟩)⟩ := by
  cases heading <;>
    simp only [Bool.false_eq_true, ↓reduceIte, commentPrinterBlock, blockPlan,
      inlineLine, blockWrites, following, newline] <;>
    cases (commentPrinterText present _ [] body) with
    | mk failed buffer => cases failed <;> cases buffer <;> rfl

theorem commentPrinterBlock_code (present : Bool) (out : IndentBuffer) (body : Bytes) :
    let lines := codeLines body
    let bytes := lines.flatMap (fun line => if line.isEmpty then [10] else 9 :: line ++ [10])
    commentPrinterBlock present (some out) (.code (some body)) =
      ⟨false, some ⟨out.content ++ bytes, lines.isEmpty && out.canUnreadByte⟩⟩ := by
  suffices general : ∀ (lines : List Bytes) (out : IndentBuffer),
      blockWrites present (some out) (lines.flatMap codeLineWrites) =
      ⟨false, some ⟨out.content ++
        lines.flatMap (fun line => if line.isEmpty then [10] else 9 :: line ++ [10]),
        lines.isEmpty && out.canUnreadByte⟩⟩ from general _ _
  intro lines
  induction lines with
  | nil => intro out; simp [blockWrites]
  | cons line rest ih =>
    intro out
    cases line <;> simp [codeLineWrites, blockWrites, newline, ih, List.append_assoc]

theorem commentPrinterBlock_list (present : Bool) (out : Option IndentBuffer)
    (items : List (Option CommentListItem)) (force : Bool) :
    let counts := items.map (Option.map (·.paragraphs.length))
    commentPrinterBlock present out (.list (some items) force) =
      match listBlankBetween force (some counts) with
      | none => ⟨true, out⟩
      | some loose =>
        items.zipIdx.foldl (fun running (item, index) =>
          following running fun buffer =>
            let separated := if index > 0 && loose then blockWrites present buffer [newline]
              else ⟨false, buffer⟩
            following separated (fun next => blockWrites present next (itemWrites item)))
          ⟨false, out⟩ := by
  have render (loose : Bool) (pairs : List (Option CommentListItem × Nat))
      (result : CommentTextResult) :
      following result (fun out => blockWrites present out
        (pairs.flatMap fun (item, index) =>
          (if index > 0 && loose then [newline] else []) ++ itemWrites item)) =
      pairs.foldl (fun running (item, index) =>
        following running fun buffer =>
          let separated := if index > 0 && loose then blockWrites present buffer [newline]
            else ⟨false, buffer⟩
          following separated (fun next => blockWrites present next (itemWrites item))) result := by
    induction pairs generalizing result with
    | nil =>
      cases result with
      | mk failed out => cases failed <;> rfl
    | cons hd rest ih =>
      rcases hd with ⟨item, index⟩
      simp only [List.flatMap_cons, List.foldl_cons, ← ih, writes_append]
      cases result with
      | mk failed out =>
        cases failed <;> simp only [following, Bool.false_eq_true, ↓reduceIte]
        split <;> simp only [blockWrites, Bool.false_eq_true, ↓reduceIte]
  simp only [commentPrinterBlock, blockPlan, Option.map_some, Option.getD_some]
  split <;> first | rfl | exact render _ _ ⟨false, out⟩

theorem commentPrinterBlock_special (present : Bool) (out : Option IndentBuffer)
    (typeName : Bytes) :
    commentPrinterBlock present out (.fallback typeName) =
      ⟨out.isNone, out.map (fun b => ⟨b.content ++ 63 :: typeName, false⟩)⟩ ∧
    commentPrinterBlock present out (.paragraph none) = ⟨true, out⟩ ∧
    commentPrinterBlock present out (.heading none) =
      ⟨true, out.map (fun b => ⟨b.content ++ [35, 32], false⟩)⟩ ∧
    commentPrinterBlock present out (.code none) = ⟨true, out⟩ ∧
    commentPrinterBlock present out (.list none false) = ⟨true, out⟩ := by
  cases out <;> exact ⟨rfl, rfl, rfl, rfl, rfl⟩

end GoLean.Go.Doc.Comment
