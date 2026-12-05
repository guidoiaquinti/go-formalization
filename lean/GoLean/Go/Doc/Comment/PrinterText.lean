import GoLean.Go.Doc.Comment.TextPrinterBlock
import GoLean.Go.Doc.Comment.BlockHelpers

namespace GoLean.Go.Doc.Comment

private abbrev Bytes := List UInt8

structure TextPrintOptions where
  linePrefix : Bytes
  codePrefix : Bytes
  width : Int

structure TextPrintBlock where
  block : PlainPrinterBlock
  forceBefore : Bool

structure TextPrintLink where
  text : Bytes
  url : Bytes
  used : Bool

structure TextPrintDoc where
  blocks : List TextPrintBlock
  links : List (Option TextPrintLink)

private def makeTextPrinter (options : TextPrintOptions) : PlainBlockPrinter :=
  ⟨⟨options.linePrefix,
    if options.width = 0 then
      80 - (GoLean.Unicode.Utf8.runeCountInString (options.linePrefix.map UInt8.toNat) : Int)
    else options.width, []⟩,
    if options.codePrefix.isEmpty then options.linePrefix ++ [9] else options.codePrefix⟩

private def needsBlank (entry : TextPrintBlock) : Option Bool :=
  match entry.block with
  | .list items force =>
    blankBefore (.list entry.forceBefore force (items.map (·.map (Option.map (·.paragraphs.length)))))
  | _ => blankBefore .other

private def printBlocks :
    List TextPrintBlock → Bool → PlainBlockPrinter → Bytes → Except Unit Bytes
  | [], _, _, out => .ok out
  | entry :: blocks, first, printer, out => do
    let blank ← if first then .ok false else
      (needsBlank entry).elim (.error ()) .ok
    let out := if blank then (writeNL (some (out ++ printer.base.linePrefix))).getD [] else out
    let result := textPrinterBlock (some printer) (some out) entry.block
    if result.panicked then throw ()
    let some printer := result.printer | throw ()
    let some out := result.output | throw ()
    printBlocks blocks false printer out

private def recordLine (link : TextPrintLink) : Bytes :=
  [91] ++ link.text ++ [93, 58, 32] ++ link.url ++ [10]

private def usedLines : List (Option TextPrintLink) → Except Unit (List Bytes)
  | [] => .ok []
  | none :: _ => .error ()
  | some link :: rest => do
    let tail ← usedLines rest
    return if link.used then recordLine link :: tail else tail

private def finishPrinted (out : Bytes) (lines : List Bytes) : Option Bytes :=
  let written := if lines.isEmpty then out else (writeNL (some out)).getD [] ++ lines.flatten
  if written.isEmpty then none else some written

/-- Go 1.27.0, src/go/doc/comment/text.go:26–64. Both link scans operate
    only on a private output buffer. A nil link in either scan therefore
    yields the same projected panic, with no returned bytes. -/
def printerText (options : Option TextPrintOptions) (doc : Option TextPrintDoc) :
    Except Unit (Option Bytes) := do
  let some options := options | throw ()
  let some doc := doc | throw ()
  let printed ← printBlocks doc.blocks true (makeTextPrinter options) []
  let links ← usedLines doc.links
  return finishPrinted printed links

private theorem usedLines_spec (links : List TextPrintLink) :
    usedLines (links.map some) = .ok ((links.filter (·.used)).map recordLine) := by
  induction links with
  | nil => rfl
  | cons link rest ih =>
    cases used : link.used <;>
      simp [usedLines, ih, used, Functor.map, Except.map]

/-- After block rendering, the exact appendix consists of all used
    definitions in encounter order, with a single trimmed blank separator. -/
theorem printerText_appendix (options : TextPrintOptions) (blocks : List TextPrintBlock)
    (links : List TextPrintLink) (printed : Bytes)
    (rendered : printBlocks blocks true (makeTextPrinter options) [] = .ok printed) :
    printerText (some options) (some ⟨blocks, links.map some⟩) =
      let lines := (links.filter (·.used)).map recordLine
      let output := if lines.isEmpty then printed
        else (writeNL (some printed)).getD [] ++ lines.flatten
      .ok (if output.isEmpty then none else some output) := by
  simp only [printerText, rendered, usedLines_spec]
  rfl

/-- The first block has no leading separator and receives the default
    code prefix and rune-adjusted default width when requested. -/
theorem printerText_singleBlock (options : TextPrintOptions) (entry : TextPrintBlock) :
    let width := if options.width = 0 then
      80 - (GoLean.Unicode.Utf8.runeCountInString (options.linePrefix.map UInt8.toNat) : Int)
      else options.width
    let inset := if options.codePrefix.isEmpty then options.linePrefix ++ [9] else options.codePrefix
    let rendered := textPrinterBlock (some ⟨⟨options.linePrefix, width, []⟩, inset⟩) (some []) entry.block
    printerText (some options) (some ⟨[entry], []⟩) =
      if rendered.panicked then .error ()
      else match rendered.printer, rendered.output with
      | some _, some out => .ok (if out.isEmpty then none else some out)
      | _, _ => .error () := by
  change _ =
    let rendered := textPrinterBlock (some (makeTextPrinter options)) (some []) entry.block
    if rendered.panicked then (Except.error () : Except Unit (Option Bytes))
    else match rendered.printer, rendered.output with
    | some _, some out => Except.ok (if out.isEmpty then none else some out)
    | _, _ => Except.error ()
  simp only [printerText, printBlocks, usedLines, finishPrinted, ite_true, bind, Except.bind,
    Bool.false_eq_true, ite_false]
  generalize textPrinterBlock (some (makeTextPrinter options)) (some []) entry.block = result
  rcases result with ⟨failed, printer, output⟩
  cases failed <;> cases printer <;> cases output <;> rfl

theorem printerText_empty (options : TextPrintOptions) :
    printerText (some options) (some ⟨[], []⟩) = .ok none := rfl

theorem printerText_nil (options : TextPrintOptions) (doc : TextPrintDoc) :
    printerText none (some doc) = .error () ∧
      printerText (some options) none = .error () := ⟨rfl,rfl⟩

private def blockPlacements (entries : List TextPrintBlock) (first : Bool) :
    List (Option Bool × PlainPrinterBlock) :=
  match entries with
  | [] => []
  | entry :: rest =>
    (if first then some false else needsBlank entry, entry.block) ::
      rest.map (fun entry => (needsBlank entry, entry.block))

private def printPlacement (prior : PlainBlockPrinter × Bytes)
    (placement : Option Bool × PlainPrinterBlock) : Except Unit (PlainBlockPrinter × Bytes) := do
  let some blank := placement.1 | throw ()
  let out := if blank then (writeNL (some (prior.2 ++ prior.1.base.linePrefix))).getD [] else prior.2
  let result := textPrinterBlock (some prior.1) (some out) placement.2
  if result.panicked then throw ()
  let some printer := result.printer | throw ()
  let some out := result.output | throw ()
  return (printer, out)

private theorem printBlocks_placements (entries : List TextPrintBlock) (first : Bool)
    (printer : PlainBlockPrinter) (out : Bytes) :
    printBlocks entries first printer out =
      ((blockPlacements entries first).foldlM printPlacement (printer, out)).map Prod.snd := by
  induction entries generalizing first printer out with
  | nil => rfl
  | cons entry rest ih =>
    have tail : rest.map (fun entry => (needsBlank entry, entry.block)) =
        blockPlacements rest false := by cases rest <;> rfl
    simp only [blockPlacements, tail, List.foldlM_cons]
    by_cases h : first = true
    · subst first
      generalize result : textPrinterBlock (some printer) (some out) entry.block = printed
      rcases printed with ⟨failed, next, written⟩
      cases failed <;> cases next <;> cases written <;>
        simp [printBlocks, printPlacement, result, bind, Except.bind, pure, Pure.pure, Except.pure,
          Except.map, ih] <;> cases rest <;> rfl
    · have hFalse : first = false := Bool.eq_false_iff.mpr h
      subst first
      cases b : needsBlank entry with
      | none => simp [printBlocks, printPlacement, b, bind, Except.bind, Except.map] <;> rfl
      | some blank =>
        cases blank
        · generalize result : textPrinterBlock (some printer) (some out) entry.block = printed
          rcases printed with ⟨failed, next, written⟩
          cases failed <;> cases next <;> cases written <;>
            simp [printBlocks, printPlacement, result, b, bind, Except.bind, pure, Pure.pure,
              Except.pure, Except.map, ih] <;> cases rest <;> rfl
        · generalize result : textPrinterBlock (some printer)
            (some ((writeNL (some (out ++ printer.base.linePrefix))).getD [])) entry.block = printed
          rcases printed with ⟨failed, next, written⟩
          cases failed <;> cases next <;> cases written <;>
            simp [printBlocks, printPlacement, result, b, bind, Except.bind, pure, Pure.pure,
              Except.pure, Except.map, ih] <;> cases rest <;> rfl

/-- The first block has no separator. Every later block follows its
    blank-before decision, with the current prefix trimmed by writeNL.
    Placement runs in encounter order and a failure stops the fold. -/
theorem printerText_placements (options : TextPrintOptions) (doc : TextPrintDoc) :
    printerText (some options) (some doc) = (do
      let (_, out) ← (blockPlacements doc.blocks true).foldlM printPlacement
        (makeTextPrinter options, [])
      let links ← usedLines doc.links
      return finishPrinted out links) := by
  simp only [printerText, printBlocks_placements]
  cases run : (blockPlacements doc.blocks true).foldlM printPlacement (makeTextPrinter options, []) with
  | error err => cases err; rfl
  | ok pair => cases pair; rfl

private theorem usedLines_nil (before : List TextPrintLink) (after : List (Option TextPrintLink)) :
    usedLines (before.map some ++ none :: after) = .error () := by
  induction before with
  | nil => rfl
  | cons link rest ih => simp [usedLines, ih, bind, Except.bind]

/-- A nil definition always prevents returning bytes, regardless of
    whether an earlier definition was used or the blocks already wrote. -/
theorem printerText_nilDefinition (options : TextPrintOptions) (blocks : List TextPrintBlock)
    (before : List TextPrintLink) (after : List (Option TextPrintLink)) :
    printerText (some options) (some ⟨blocks, before.map some ++ none :: after⟩) = .error () := by
  cases h : printBlocks blocks true (makeTextPrinter options) [] with
  | error err => cases err; simp [printerText, h, bind, Except.bind]
  | ok out => simp [printerText, h, usedLines_nil, bind, Except.bind]


end GoLean.Go.Doc.Comment
