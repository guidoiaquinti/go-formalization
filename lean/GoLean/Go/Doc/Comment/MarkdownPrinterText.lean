import GoLean.Bytes.TrimSpace
import GoLean.Go.Doc.Comment.InlineRender

namespace GoLean.Go.Doc.Comment

private abbrev Bytes := List (BitVec 8)

inductive MarkdownTextOutput where
  | separate (buffer : Option MarkdownBuffer)
  | scratch

structure MarkdownTextResult where
  panicked : Bool
  scratch : Option MarkdownBuffer
  output : Option MarkdownBuffer

private def decimal (byte : BitVec 8) : Bool := 48 ≤ byte.toNat && byte.toNat ≤ 57

private def lineStartMarker (byte : BitVec 8) : Bool :=
  byte == 43 || byte == 45 || byte == 42 || byte == 35

private def orderedMarker (byte : BitVec 8) : Bool := byte == 46 || byte == 41

private def escapeLineStart : Bytes → Bytes
  | [] => []
  | first :: rest =>
    if lineStartMarker first then 92 :: first :: rest
    else if decimal first then
      let digits := rest.takeWhile decimal
      let suffix := rest.dropWhile decimal
      match suffix with
      | [] => first :: rest
      | marker :: _ =>
        if orderedMarker marker then first :: (digits ++ 92 :: suffix) else first :: rest
    else first :: rest

private def trimmed (scratch : MarkdownBuffer) : Bytes :=
  ((GoLean.Bytes.trimSpace scratch.bytes 0).map Prod.fst).getD []

private def outputBuffer (scratch : Option MarkdownBuffer) :
    MarkdownTextOutput → Option MarkdownBuffer
  | .separate out => out
  | .scratch => scratch

private def finishMarkdownText (scratch : MarkdownBuffer) (output : MarkdownTextOutput) :
    MarkdownTextResult :=
  let line := trimmed scratch
  let out := outputBuffer (some scratch) output
  if line.isEmpty then ⟨false, some scratch, out⟩
  else
    match out with
    | none => ⟨true, some scratch, none⟩
    | some buffer =>
      let written : MarkdownBuffer := ⟨buffer.bytes ++ escapeLineStart line, false⟩
      ⟨false, match output with | .scratch => some written | _ => some scratch, some written⟩

/-- Go 1.27.0, src/go/doc/comment/markdown.go:96–120. Reset the scratch
    buffer, render inline text into it, trim its edges, then escape any
    active line-start marker. Output can be the scratch buffer itself. -/
def mdPrinterText (receiver : Option (Option DocLinkPrinter)) (output : MarkdownTextOutput)
    (text : MarkdownText) : MarkdownTextResult :=
  match receiver with
  | none => ⟨true, none, outputBuffer none output⟩
  | some printer =>
    let (panicked, scratch) := rawText printer (some ⟨[], false⟩) text
    if panicked then ⟨true, scratch, outputBuffer scratch output⟩
    else
      match scratch with
      | none => ⟨true, none, outputBuffer none output⟩
      | some scratch => finishMarkdownText scratch output

private theorem takeWhile_digits (digits rest : Bytes)
    (all : ∀ b ∈ digits, decimal b = true) :
    (digits ++ rest).takeWhile decimal = digits ++ rest.takeWhile decimal ∧
    (digits ++ rest).dropWhile decimal = rest.dropWhile decimal := by
  induction digits with
  | nil => simp
  | cons d ds ih =>
    have yes := all d (by simp)
    have tail : ∀ b ∈ ds, decimal b = true := fun b h => all b (by simp [h])
    simp [yes, (ih tail).1, (ih tail).2]

theorem mdPrinterText_emptyLine (printer : Option DocLinkPrinter) (output : MarkdownTextOutput)
    (text : MarkdownText) (scratch : MarkdownBuffer)
    (raw : rawText printer (some ⟨[], false⟩) text = (false, some scratch))
    (empty : trimmed scratch = []) :
    mdPrinterText (some printer) output text =
      ⟨false, some scratch, outputBuffer (some scratch) output⟩ := by
  simp [mdPrinterText, raw, finishMarkdownText, empty]

theorem mdPrinterText_marker (printer : Option DocLinkPrinter) (out scratch : MarkdownBuffer)
    (text : MarkdownText) (first : BitVec 8) (rest : Bytes)
    (raw : rawText printer (some ⟨[], false⟩) text = (false, some scratch))
    (line : trimmed scratch = first :: rest) (marker : lineStartMarker first = true) :
    mdPrinterText (some printer) (.separate (some out)) text =
      ⟨false, some scratch, some ⟨out.bytes ++ 92 :: first :: rest, false⟩⟩ := by
  simp [mdPrinterText, raw, finishMarkdownText, line, outputBuffer, escapeLineStart, marker]

theorem mdPrinterText_ordered (printer : Option DocLinkPrinter) (out scratch : MarkdownBuffer)
    (text : MarkdownText) (first stop : BitVec 8) (digits rest : Bytes)
    (raw : rawText printer (some ⟨[], false⟩) text = (false, some scratch))
    (line : trimmed scratch = first :: (digits ++ stop :: rest))
    (firstDigit : decimal first = true) (digitsOnly : ∀ digit ∈ digits, decimal digit = true)
    (stopDigit : decimal stop = false) (stopMarker : orderedMarker stop = true) :
    mdPrinterText (some printer) (.separate (some out)) text =
      ⟨false, some scratch, some ⟨out.bytes ++ first :: (digits ++ 92 :: stop :: rest), false⟩⟩ := by
  have notMarker : lineStartMarker first = false := by
    simp [decimal] at firstDigit
    simp only [lineStartMarker, Bool.or_eq_false_iff, beq_eq_false_iff_ne]
    have different (b : BitVec 8) (small : b.toNat < 48) : first ≠ b := by
      intro eq
      rw [eq] at firstDigit
      omega
    exact ⟨⟨⟨different 43 (by decide), different 45 (by decide)⟩, different 42 (by decide)⟩,
      different 35 (by decide)⟩
  have pieces := takeWhile_digits digits (stop :: rest) digitsOnly
  simp [mdPrinterText, raw, finishMarkdownText, line, outputBuffer, escapeLineStart, notMarker,
    firstDigit, pieces.1, pieces.2, List.takeWhile, List.dropWhile, stopDigit, stopMarker]

theorem mdPrinterText_passthrough (printer : Option DocLinkPrinter) (out scratch : MarkdownBuffer)
    (text : MarkdownText) (head : BitVec 8) (tail : Bytes)
    (raw : rawText printer (some ⟨[], false⟩) text = (false, some scratch))
    (line : trimmed scratch = head :: tail) (clear : lineStartMarker head = false)
    (ordinary : decimal head = false ∨ ((tail.dropWhile decimal).head?).all
      (fun stop => !orderedMarker stop) = true) :
    mdPrinterText (some printer) (.separate (some out)) text =
      ⟨false, some scratch, some ⟨out.bytes ++ head :: tail, false⟩⟩ := by
  simp only [mdPrinterText, raw, Bool.false_eq_true, ↓reduceIte, finishMarkdownText, line,
    List.isEmpty_cons, outputBuffer, escapeLineStart, clear]
  rcases ordinary with notDigit | noMarker
  · simp [notDigit]
  · cases suffix : tail.dropWhile decimal with
    | nil => simp
    | cons stop rest =>
      simp only [suffix, List.head?_cons, Option.all_some, Bool.not_eq_true'] at noMarker
      simp [noMarker]

theorem mdPrinterText_failedRaw (printer : Option DocLinkPrinter) (out : MarkdownTextOutput)
    (text : MarkdownText) (scratch : Option MarkdownBuffer)
    (failed : rawText printer (some ⟨[], false⟩) text = (true, scratch)) :
    mdPrinterText (some printer) out text = ⟨true, scratch, outputBuffer scratch out⟩ := by
  simp [mdPrinterText, failed]

theorem mdPrinterText_alias (printer : Option DocLinkPrinter) (text : MarkdownText)
    (scratch : MarkdownBuffer)
    (raw : rawText printer (some ⟨[], false⟩) text = (false, some scratch)) :
    let line := trimmed scratch
    let final := if line.isEmpty then scratch else
      MarkdownBuffer.mk (scratch.bytes ++ escapeLineStart line) false
    mdPrinterText (some printer) .scratch text = ⟨false, some final, some final⟩ := by
  simp [mdPrinterText, raw, finishMarkdownText, outputBuffer]
  split <;> rfl

end GoLean.Go.Doc.Comment
