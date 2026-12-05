import GoLean.Go.Doc.Comment.HeadingDefaultID
import GoLean.Go.Doc.Comment.DocLinkURL

namespace GoLean.Go.Doc.Comment

private abbrev Bytes := List (BitVec 8)

private def plainWrites : HeadingText → List Bytes
  | .empty => []
  | .plain bytes rest | .italic bytes rest => bytes :: plainWrites rest
  | .link body rest | .docLink body rest => plainWrites body ++ plainWrites rest
  | .ignored rest => plainWrites rest

/-- Go 1.27.0, src/go/doc/comment/text.go:166–180. The receiver is unused.
Absent builder state represents a nil pointer. An actual write, including
an empty write, panics with that pointer. -/
def oneLongLine (_receiverPresent : Bool) (out : Option Bytes) (text : HeadingText) :
    Option (Option Bytes) :=
  match plainWrites text with
  | [] => some out
  | bytes :: rest => out.map fun prefixBytes => some (prefixBytes ++ (bytes :: rest).flatten)

theorem oneLongLine_spec (receiver : Bool) (out : Bytes) (text : HeadingText) :
    oneLongLine receiver (some out) text = some (some (out ++ headingTextBytes text)) := by
  have flatten (text : HeadingText) : (plainWrites text).flatten = headingTextBytes text := by
    induction text <;> simp_all [plainWrites, headingTextBytes, List.flatten_append]
  unfold oneLongLine
  cases h : plainWrites text <;> simp [← flatten text, h]

theorem oneLongLine_nilBuilder (receiver : Bool) (text : HeadingText) :
    oneLongLine receiver none text = if (plainWrites text).isEmpty then some none else none := by
  unfold oneLongLine
  cases plainWrites text <;> rfl

/-- Finite Markdown text with real link labels and lowered DocLink targets.
A nil text interface is ignored. -/
inductive MarkdownText where
  | empty
  | plain (bytes : Bytes) (rest : MarkdownText)
  | italic (bytes : Bytes) (rest : MarkdownText)
  | link (url : Bytes) (body rest : MarkdownText)
  | docLink (target : LinkTarget) (body rest : MarkdownText)
  | ignored (rest : MarkdownText)

private def escapeByte (b : BitVec 8) : Bytes :=
  if b = 10 then [32]
  else if b ∈ ([96, 95, 42, 91, 60, 92] : Bytes) then [92, b]
  else [b]

private def urlBytes (url : List UInt8) : Bytes :=
  url.flatMap fun b =>
    if b == 40 then [37, 50, 56]
    else if b == 41 then [37, 50, 57]
    else [b.toBitVec]

/-- Each action is one write or a resolved panic. Successful actions
before the first panic remain observable. Byte-level escaping is
coalesced into one write because even an empty Plain invokes WriteString. -/
private def markdownWrites (printer : Option DocLinkPrinter) : MarkdownText → List (Option Bytes)
  | .empty => []
  | .plain bytes rest => some (bytes.flatMap escapeByte) :: markdownWrites printer rest
  | .italic bytes rest =>
    [some [42], some (bytes.flatMap escapeByte), some [42]] ++ markdownWrites printer rest
  | .link url body rest =>
    [some [91]] ++ markdownWrites printer body ++
      [some [93, 40], some url, some [41]] ++ markdownWrites printer rest
  | .docLink target body rest =>
    match (docLinkURL printer (some target)).2 with
    | none => [none]
    | some [] => markdownWrites printer body ++ markdownWrites printer rest
    | some (b :: bs) => [some [91]] ++ markdownWrites printer body ++
        [some [93, 40], some (urlBytes (b :: bs)), some [41]] ++ markdownWrites printer rest
  | .ignored rest => markdownWrites printer rest

structure MarkdownBuffer where
  bytes : Bytes
  canUnreadByte : Bool

private def writeMarkdown (buffer : Option MarkdownBuffer) :
    List (Option Bytes) → Bool × Option MarkdownBuffer
  | [] => (false, buffer)
  | none :: _ => (true, buffer)
  | some bytes :: rest =>
    match buffer with
    | none => (true, none)
    | some state => writeMarkdown (some ⟨state.bytes ++ bytes, false⟩) rest

/-- Go 1.27.0, src/go/doc/comment/markdown.go:125–198.
Models the result or panic, bytes already written, and UnreadByte validity.
The effective embedded Printer is read only while selecting DocLink URLs. -/
def rawText (printer : Option DocLinkPrinter) (buffer : Option MarkdownBuffer)
    (text : MarkdownText) : Bool × Option MarkdownBuffer :=
  writeMarkdown buffer (markdownWrites printer text)

theorem rawText_buffer_spec (printer : Option DocLinkPrinter) (buffer : MarkdownBuffer)
    (text : MarkdownText) :
    rawText printer (some buffer) text =
      let actions := markdownWrites printer text
      let writes := actions.takeWhile Option.isSome
      (actions.length != writes.length,
       some ⟨buffer.bytes ++ (writes.filterMap id).flatten, writes.isEmpty && buffer.canUnreadByte⟩) := by
  have run (actions : List (Option Bytes)) (buffer : MarkdownBuffer) :
      writeMarkdown (some buffer) actions =
        let writes := actions.takeWhile Option.isSome
        (actions.length != writes.length,
         some ⟨buffer.bytes ++ (writes.filterMap id).flatten, writes.isEmpty && buffer.canUnreadByte⟩) := by
    induction actions generalizing buffer with
    | nil => simp [writeMarkdown]
    | cons action rest ih =>
      cases action with
      | none => simp [writeMarkdown]
      | some bytes => simp [writeMarkdown, ih, List.append_assoc]
  exact run _ buffer

theorem rawText_nilBuffer (printer : Option DocLinkPrinter) (text : MarkdownText) :
    rawText printer none text = (!(markdownWrites printer text).isEmpty, none) := by
  unfold rawText
  cases actions : markdownWrites printer text with
  | nil => rfl
  | cons action rest => cases action <;> rfl

theorem rawText_plain (printer : Option DocLinkPrinter) (out : MarkdownBuffer) (text : Bytes) :
    rawText printer (some out) (.plain text .empty) =
      (false, some ⟨out.bytes ++ text.flatMap escapeByte, false⟩) := rfl

theorem rawText_docLink_unresolved (printer : Option DocLinkPrinter) (out : Option MarkdownBuffer)
    (target : LinkTarget) (body : MarkdownText)
    (failed : (docLinkURL printer (some target)).2 = none) :
    rawText printer out (.docLink target body .empty) = (true, out) := by
  simp [rawText, markdownWrites, failed, writeMarkdown]

private theorem writeMarkdown_append (buffer : Option MarkdownBuffer)
    (prefixActions suffixActions : List (Option Bytes)) :
    writeMarkdown buffer (prefixActions ++ suffixActions) =
      let (failed, remaining) := writeMarkdown buffer prefixActions
      if failed then (true, remaining) else writeMarkdown remaining suffixActions := by
  induction prefixActions generalizing buffer with
  | nil => rfl
  | cons action rest ih =>
    cases action with
    | none => rfl
    | some bytes => cases buffer <;> simp [writeMarkdown, ih] <;> rfl

theorem rawText_italic (printer : Option DocLinkPrinter) (out : MarkdownBuffer) (text : Bytes) :
    rawText printer (some out) (.italic text .empty) =
      (false, some ⟨out.bytes ++ [42] ++ text.flatMap escapeByte ++ [42], false⟩) := rfl

/-- An empty resolved URL adds no link delimiters. The body and remaining
    nodes share the buffer, and a failure in the body suppresses the rest. -/
theorem rawText_docLink_emptyURL (printer : Option DocLinkPrinter) (out : Option MarkdownBuffer)
    (target : LinkTarget) (body rest : MarkdownText)
    (resolved : (docLinkURL printer (some target)).2 = some []) :
    rawText printer out (.docLink target body rest) =
      let (failed, remaining) := rawText printer out body
      if failed then (true, remaining) else rawText printer remaining rest := by
  simp only [rawText, markdownWrites, resolved, writeMarkdown_append]
  rfl

private theorem rawText_anchorWrites (printer : Option DocLinkPrinter) (out : MarkdownBuffer)
    (url : Bytes) (body rest : MarkdownText) :
    writeMarkdown (some out)
      ([some [91]] ++ markdownWrites printer body ++
        [some [93, 40], some url, some [41]] ++ markdownWrites printer rest) =
      let (failed, remaining) := rawText printer (some ⟨out.bytes ++ [91], false⟩) body
      if failed then (true, remaining)
      else writeMarkdown remaining ([some [93, 40], some url, some [41]] ++ markdownWrites printer rest) := by
  rw [List.append_assoc]
  change writeMarkdown (some ⟨out.bytes ++ [91], false⟩)
    (markdownWrites printer body ++ ([some [93, 40], some url, some [41]] ++ markdownWrites printer rest)) = _
  exact writeMarkdown_append _ _ _

/-- Ordinary links write their raw URL. A body panic retains prior bytes but
    prevents the closing delimiters, URL and later nodes from being written. -/
theorem rawText_link (printer : Option DocLinkPrinter) (out next : MarkdownBuffer)
    (url : Bytes) (body rest : MarkdownText)
    (rendered : rawText printer (some ⟨out.bytes ++ [91], false⟩) body = (false, some next)) :
    rawText printer (some out) (.link url body rest) =
      rawText printer (some ⟨next.bytes ++ [93, 40] ++ url ++ [41], false⟩) rest := by
  unfold rawText at ⊢
  rw [markdownWrites, rawText_anchorWrites, rendered]
  rfl

theorem rawText_link_bodyPanic (printer : Option DocLinkPrinter) (out : MarkdownBuffer)
    (url : Bytes) (body rest : MarkdownText) (remaining : Option MarkdownBuffer)
    (failed : rawText printer (some ⟨out.bytes ++ [91], false⟩) body = (true, remaining)) :
    rawText printer (some out) (.link url body rest) = (true, remaining) := by
  unfold rawText at ⊢
  rw [markdownWrites, rawText_anchorWrites, failed]
  rfl

/-- A nonempty resolved document URL receives percent escapes for the two
    parentheses. All other URL bytes, including literal percent bytes,
    are written unchanged. -/
theorem rawText_docLink_url (printer : Option DocLinkPrinter) (out next : MarkdownBuffer)
    (target : LinkTarget) (body rest : MarkdownText) (byte : UInt8) (tail : List UInt8)
    (resolved : (docLinkURL printer (some target)).2 = some (byte :: tail))
    (rendered : rawText printer (some ⟨out.bytes ++ [91], false⟩) body = (false, some next)) :
    rawText printer (some out) (.docLink target body rest) =
      let escaped := (byte :: tail).flatMap fun b =>
        if b == 40 then [37, 50, 56] else if b == 41 then [37, 50, 57] else [b.toBitVec]
      rawText printer (some ⟨next.bytes ++ [93, 40] ++ escaped ++ [41], false⟩) rest := by
  unfold rawText at ⊢
  simp only [markdownWrites, resolved]
  rw [rawText_anchorWrites, rendered]
  rfl

theorem rawText_docLink_bodyPanic (printer : Option DocLinkPrinter) (out : MarkdownBuffer)
    (target : LinkTarget) (body rest : MarkdownText) (byte : UInt8) (tail : List UInt8)
    (resolved : (docLinkURL printer (some target)).2 = some (byte :: tail))
    (remaining : Option MarkdownBuffer)
    (failed : rawText printer (some ⟨out.bytes ++ [91], false⟩) body = (true, remaining)) :
    rawText printer (some out) (.docLink target body rest) = (true, remaining) := by
  unfold rawText at ⊢
  simp only [markdownWrites, resolved]
  rw [rawText_anchorWrites, failed]
  rfl

end GoLean.Go.Doc.Comment
