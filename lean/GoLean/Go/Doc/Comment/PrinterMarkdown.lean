import GoLean.Go.Doc.Comment.HeadingLevel
import GoLean.Go.Doc.Comment.MarkdownPrinterBlock

namespace GoLean.Go.Doc.Comment

private abbrev Bytes := List (BitVec 8)

structure MarkdownPrintOptions where
  headingLevel : Int
  config : DocLinkPrinter

structure MarkdownPrintDoc where
  content : List MarkdownBlock

private def makeMarkdownPrinter (options : MarkdownPrintOptions) : MarkdownBlockPrinter :=
  ⟨some options.config, List.replicate (headingLevel options.headingLevel).toNat 35 ++ [32],
    ⟨[], false⟩⟩

private abbrev MarkdownPrintState := MarkdownBlockPrinter × Bytes

private def printMarkdownBlock (state : MarkdownPrintState) (block : MarkdownBlock) :
    Except Unit MarkdownPrintState := do
  let rendered := mdPrinterBlock (some state.1) (.separate (some ⟨state.2, false⟩)) block
  if rendered.panicked then throw ()
  let some printer := rendered.printer | throw ()
  let some buffer := rendered.output | throw ()
  return (printer, buffer.bytes)

private def printMarkdownBlocks :
    List MarkdownBlock → Bool → MarkdownPrintState → Except Unit MarkdownPrintState
  | [], _, state => .ok state
  | head :: rest, initial, state => do
    let start := if initial then state else (state.1, state.2 ++ [10])
    let next ← printMarkdownBlock start head
    printMarkdownBlocks rest false next

private def markdownBytes (bytes : Bytes) : Option Bytes :=
  if bytes.isEmpty then none else some bytes

/-- Go 1.27.0, src/go/doc/comment/markdown.go:22–36. Construct the
    heading prefix once, preserve scratch across rendered blocks, and
    insert a single LF before every block after the first. Doc.Links
    is unread, and private output before a panic is unobservable. -/
def printerMarkdown (options : Option MarkdownPrintOptions) (doc : Option MarkdownPrintDoc) :
    Except Unit (Option Bytes) := do
  let some options := options | throw ()
  let some doc := doc | throw ()
  let (_, bytes) ← printMarkdownBlocks doc.content true (makeMarkdownPrinter options, [])
  return markdownBytes bytes

private def separatorStep (state : Except Unit MarkdownPrintState) (block : MarkdownBlock) :
    Except Unit MarkdownPrintState := do
  let (p, bytes) ← state
  printMarkdownBlock (p, bytes ++ [10]) block

private theorem printMarkdownBlocks_tail (blocks : List MarkdownBlock) (state : MarkdownPrintState) :
    printMarkdownBlocks blocks false state = blocks.foldl separatorStep (.ok state) := by
  induction blocks generalizing state with
  | nil => rfl
  | cons block rest ih =>
    simp only [printMarkdownBlocks, Bool.false_eq_true, ↓reduceIte, List.foldl_cons, separatorStep,
      bind, Except.bind]
    cases printMarkdownBlock (state.1, state.2 ++ [10]) block with
    | ok next => exact ih next
    | error err =>
      suffices stable : rest.foldl separatorStep (.error err) = .error err from stable.symm
      clear ih
      induction rest with
      | nil => rfl
      | cons block rest ih => exact ih

theorem printerMarkdown_blocks (options : MarkdownPrintOptions) (first : MarkdownBlock)
    (rest : List MarkdownBlock) :
    let lead := List.replicate (headingLevel options.headingLevel).toNat (35 : BitVec 8) ++ [32]
    let printer : MarkdownBlockPrinter := ⟨some options.config, lead, ⟨[], false⟩⟩
    printerMarkdown (some options) (some ⟨first :: rest⟩) =
      let initial := printMarkdownBlock (printer, []) first
      (rest.foldl separatorStep initial).map (fun (_, out) => markdownBytes out) := by
  simp only [printerMarkdown, printMarkdownBlocks, makeMarkdownPrinter, bind, Except.bind,
    ↓reduceIte]
  cases h : printMarkdownBlock (makeMarkdownPrinter options, []) first with
  | ok next =>
    simp only [makeMarkdownPrinter] at h
    rw [h]
    simp only [printMarkdownBlocks_tail]
    cases rest.foldl separatorStep (.ok next) <;> rfl
  | error err =>
    simp only [makeMarkdownPrinter] at h
    rw [h]
    suffices stable : rest.foldl separatorStep (.error err) = .error err by rw [stable]; rfl
    induction rest with
    | nil => rfl
    | cons block rest ih => exact ih

theorem printerMarkdown_empty (options : MarkdownPrintOptions) :
    printerMarkdown (some options) (some ⟨[]⟩) = .ok none := rfl

theorem printerMarkdown_nil (options : MarkdownPrintOptions) (doc : MarkdownPrintDoc) :
    printerMarkdown none (some doc) = .error () ∧
    printerMarkdown (some options) none = .error () := ⟨rfl, rfl⟩

end GoLean.Go.Doc.Comment
