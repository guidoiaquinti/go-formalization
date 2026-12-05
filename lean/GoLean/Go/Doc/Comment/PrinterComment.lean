import GoLean.Go.Doc.Comment.CommentPrinterBlock
import GoLean.Go.Doc.Comment.BlockHelpers

namespace GoLean.Go.Doc.Comment

private abbrev Bytes := List UInt8

structure CommentPrintBlock where
  block : CommentBlock
  forceBefore : Bool

structure CommentPrintLink where
  text : Bytes
  url : Bytes
  used : Bool

structure CommentPrintDoc where
  blocks : List CommentPrintBlock
  links : List (Option CommentPrintLink)

private def commentBlankBefore (entry : CommentPrintBlock) : Option Bool :=
  match entry.block with
  | .list items force =>
    blankBefore (.list entry.forceBefore force (items.map (·.map (Option.map (·.paragraphs.length)))))
  | _ => blankBefore .other

private def renderCommentBlocks (present : Bool) :
    List CommentPrintBlock → Bool → Bytes → Except Unit Bytes
  | [], _, out => .ok out
  | entry :: blocks, initial, out => do
    let blank ← if initial then .ok false else
      (commentBlankBefore entry).elim (.error ()) .ok
    let start := if blank then out ++ [10] else out
    let rendered := commentPrinterBlock present (some ⟨start, false⟩) entry.block
    if rendered.panicked then throw ()
    let some out := rendered.buffer | throw ()
    renderCommentBlocks present blocks false out.content

private def definitionLine (link : CommentPrintLink) : Bytes :=
  [91] ++ link.text ++ [93, 58, 32] ++ link.url ++ [10]

private def renderDefinitions (used : Bool) :
    List (Option CommentPrintLink) → Bool → Bytes → Except Unit Bytes
  | [], _, out => .ok out
  | none :: _, _, _ => .error ()
  | some defn :: rest, first, out =>
    if defn.used == used then
      renderDefinitions used rest false (out ++ (if first then [10] else []) ++ definitionLine defn)
    else renderDefinitions used rest first out

private def finishComment (bytes : Bytes) : Option Bytes :=
  if bytes.isEmpty then none else some bytes

/-- Go 1.27.0, src/go/doc/comment/print.go:155–188. Render blocks into
    a fresh buffer, then run one pass per link-definition group. A nil
    receiver is usable because the renderer reads no Printer fields.
    The private buffer is unobservable after a panic. -/
def printerComment (present : Bool) (doc : Option CommentPrintDoc) : Except Unit (Option Bytes) := do
  let some doc := doc | throw ()
  let printed ← renderCommentBlocks present doc.blocks true []
  let used ← renderDefinitions true doc.links true printed
  let unused ← renderDefinitions false doc.links true used
  return finishComment unused

private def group (used : Bool) (links : List CommentPrintLink) : List Bytes :=
  ((links.filter (fun link => link.used == used)).map definitionLine)

private theorem renderDefinitions_spec (used : Bool) (links : List CommentPrintLink)
    (first : Bool) (out : Bytes) :
    renderDefinitions used (links.map some) first out =
      let lines := group used links
      .ok (out ++ (if first && !lines.isEmpty then [10] else []) ++ lines.flatten) := by
  induction links generalizing first out with
  | nil => simp [renderDefinitions, group]
  | cons link tail ih =>
    cases h : (link.used == used) <;> cases first <;>
      simp [renderDefinitions, h, ih, group, List.append_assoc]

theorem printerComment_appendix (present : Bool) (blocks : List CommentPrintBlock)
    (links : List CommentPrintLink) (printed : Bytes)
    (rendered : renderCommentBlocks present blocks true [] = .ok printed) :
    let used := group true links
    let unused := group false links
    printerComment present (some ⟨blocks, links.map some⟩) =
      .ok (finishComment (printed ++ (if used.isEmpty then [] else 10 :: used.flatten) ++
        (if unused.isEmpty then [] else 10 :: unused.flatten))) := by
  simp only [printerComment, rendered, bind, Except.bind, renderDefinitions_spec, Bool.true_and,
    pure, Pure.pure]
  by_cases a : (group true links).isEmpty = true <;>
    by_cases b : (group false links).isEmpty = true <;>
    simp_all [List.isEmpty_iff, List.append_assoc, Except.pure]

private theorem renderDefinitions_nil (used : Bool) (xs ys : List (Option CommentPrintLink))
    (first : Bool) (out : Bytes) :
    renderDefinitions used (xs ++ none :: ys) first out = .error () := by
  induction xs generalizing first out with
  | nil => rfl
  | cons x rest ih =>
    cases x with
    | none => rfl
    | some x => simp [renderDefinitions, ih]

theorem printerComment_nilDefinition (present : Bool) (blocks : List CommentPrintBlock)
    (before after : List (Option CommentPrintLink)) :
    printerComment present (some ⟨blocks, before ++ none :: after⟩) = .error () := by
  simp only [printerComment, bind, Except.bind]
  cases renderCommentBlocks present blocks true [] <;> simp [renderDefinitions_nil]

theorem printerComment_block (present : Bool) (first : CommentPrintBlock)
    (rest : List CommentPrintBlock) (links : List (Option CommentPrintLink)) :
    let rendered := commentPrinterBlock present (some ⟨[], false⟩) first.block
    printerComment present (some ⟨first :: rest, links⟩) =
      if rendered.panicked then .error ()
      else match rendered.buffer with
      | none => .error ()
      | some out => do
        let bytes ← renderCommentBlocks present rest false out.content
        let used ← renderDefinitions true links true bytes
        let unused ← renderDefinitions false links true used
        return finishComment unused := by
  simp only [printerComment, renderCommentBlocks, bind, Except.bind, Bool.false_eq_true, ↓reduceIte]
  cases commentPrinterBlock present (some ⟨[], false⟩) first.block with
  | mk failed buffer => cases failed <;> cases buffer <;> rfl

theorem printerComment_laterBlock (present : Bool) (first next : CommentPrintBlock)
    (rest : List CommentPrintBlock) (links : List (Option CommentPrintLink))
    (previous : Bytes) (unread blank : Bool)
    (firstOutput : commentPrinterBlock present (some ⟨[], false⟩) first.block =
      ⟨false, some ⟨previous, unread⟩⟩)
    (spacing : commentBlankBefore next = some blank) :
    let start := if blank then previous ++ [10] else previous
    let rendered := commentPrinterBlock present (some ⟨start, false⟩) next.block
    printerComment present (some ⟨first :: next :: rest, links⟩) =
      if rendered.panicked then .error ()
      else match rendered.buffer with
      | none => .error ()
      | some out => do
        let bytes ← renderCommentBlocks present rest false out.content
        let used ← renderDefinitions true links true bytes
        let unused ← renderDefinitions false links true used
        return finishComment unused := by
  rw [printerComment_block, firstOutput]
  simp only [renderCommentBlocks, bind, Except.bind, spacing, Option.elim, Bool.false_eq_true,
    ↓reduceIte]
  cases commentPrinterBlock present (some ⟨if blank then previous ++ [10] else previous, false⟩)
      next.block with
  | mk failed buffer => cases failed <;> cases buffer <;> rfl

theorem printerComment_empty (present : Bool) :
    printerComment present (some ⟨[], []⟩) = .ok none ∧ printerComment present none = .error () :=
  ⟨rfl, rfl⟩

end GoLean.Go.Doc.Comment
