import GoLean.Go.Doc.Comment.InlineRender

namespace GoLean.Go.Doc.Comment

private abbrev Bytes := List (BitVec 8)

private def htmlSubstitution (b : BitVec 8) : Option Bytes :=
  if b = 60 then some [38, 108, 116, 59]
  else if b = 38 then some [38, 97, 109, 112, 59]
  else if b = 34 then some [38, 113, 117, 111, 116, 59]
  else if b = 39 then some [38, 97, 112, 111, 115, 59]
  else if b = 62 then some [38, 103, 116, 59]
  else none

private def markdownSubstitution (b : BitVec 8) : Option Bytes :=
  if b = 10 then some [32]
  else if b ∈ ([96, 95, 42, 91, 60, 92] : Bytes) then some [92, b]
  else none

/-- The suffix after the latest substitution is stored in reverse. Each
substitution flushes the unchanged suffix and writes the replacement.
The return flushes the last suffix, even if it is empty. -/
private def escapeSpans (replace : BitVec 8 → Option Bytes) (pending : Bytes) : Bytes → Bytes
  | [] => pending.reverse
  | b :: rest =>
    match replace b with
    | none => escapeSpans replace (b :: pending) rest
    | some encoded => pending.reverse ++ encoded ++ escapeSpans replace [] rest

private theorem escapeSpans_spec (replace : BitVec 8 → Option Bytes) (pending text : Bytes) :
    escapeSpans replace pending text =
      pending.reverse ++ text.flatMap (fun b => (replace b).getD [b]) := by
  induction text generalizing pending with
  | nil => simp [escapeSpans]
  | cons b rest ih =>
    cases h : replace b <;> simp [escapeSpans, h, ih, List.append_assoc]

/-- Go 1.27.0, src/go/doc/comment/html.go:142–169. The receiver is unused.
The source always writes to the buffer and clears its unread-byte state. -/
def htmlPrinterEscape (_receiverPresent : Bool) (out : Option MarkdownBuffer) (text : Bytes) :
    Option MarkdownBuffer :=
  out.map fun state => ⟨state.bytes ++ escapeSpans htmlSubstitution [] text, false⟩

/-- Go 1.27.0, src/go/doc/comment/markdown.go:160–188. The receiver is unused.
The source always writes to the buffer and clears its unread-byte state. -/
def mdPrinterEscape (_receiverPresent : Bool) (out : Option MarkdownBuffer) (text : Bytes) :
    Option MarkdownBuffer :=
  out.map fun state => ⟨state.bytes ++ escapeSpans markdownSubstitution [] text, false⟩

theorem htmlPrinterEscape_spec (receiver : Bool) (out : MarkdownBuffer) (text : Bytes) :
    htmlPrinterEscape receiver (some out) text =
      some ⟨out.bytes ++ text.flatMap (fun b => (htmlSubstitution b).getD [b]), false⟩ := by
  simp [htmlPrinterEscape, escapeSpans_spec]

theorem mdPrinterEscape_spec (receiver : Bool) (out : MarkdownBuffer) (text : Bytes) :
    mdPrinterEscape receiver (some out) text =
      some ⟨out.bytes ++ text.flatMap (fun b => (markdownSubstitution b).getD [b]), false⟩ := by
  simp [mdPrinterEscape, escapeSpans_spec]

theorem htmlPrinterEscape_nil (receiver : Bool) (text : Bytes) :
    htmlPrinterEscape receiver none text = none := rfl

theorem mdPrinterEscape_nil (receiver : Bool) (text : Bytes) :
    mdPrinterEscape receiver none text = none := rfl

theorem mdPrinterEscape_plain (receiver : Bool) (out : MarkdownBuffer) (text : Bytes) :
    (false, mdPrinterEscape receiver (some out) text) =
      rawText none (some out) (.plain text .empty) := by
  rw [mdPrinterEscape_spec, rawText_plain]
  congr 3
  apply congrArg (out.bytes ++ ·)
  apply congrArg (List.flatMap · text)
  funext b
  change (markdownSubstitution b).getD [b] =
    (if b = 10 then [32] else if b ∈ ([96, 95, 42, 91, 60, 92] : Bytes) then [92, b] else [b])
  simp only [markdownSubstitution]
  split
  · rfl
  · split <;> rfl

end GoLean.Go.Doc.Comment
