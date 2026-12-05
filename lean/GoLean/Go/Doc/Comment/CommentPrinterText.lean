import GoLean.Go.Doc.Comment.PrinterIndent

namespace GoLean.Go.Doc.Comment

private abbrev Bytes := List UInt8

inductive CommentText where
  | empty
  | plain (body : Bytes) (rest : CommentText)
  | italic (body : Bytes) (rest : CommentText)
  | link (auto : Bool) (body rest : CommentText)
  | docLink (body rest : CommentText)
  | nilLink (rest : CommentText)
  | nilDocLink (rest : CommentText)
  | ignored (rest : CommentText)

private inductive TextWrite where
  | indented (body : Bytes)
  | literal (body : Bytes)
  | panic

private def commentWrites : CommentText → List TextWrite
  | .empty => []
  | .plain body rest | .italic body rest => .indented body :: commentWrites rest
  | .link true body rest => commentWrites body ++ commentWrites rest
  | .link false body rest | .docLink body rest =>
    .literal [91] :: (commentWrites body ++ .literal [93] :: commentWrites rest)
  | .nilLink _ => [.panic]
  | .nilDocLink _ => [.literal [91], .panic]
  | .ignored rest => commentWrites rest

structure CommentTextResult where
  panicked : Bool
  buffer : Option IndentBuffer

private def applyWrites (padding : Bytes) (out : Option IndentBuffer) :
    List TextWrite → CommentTextResult
  | [] => ⟨false, out⟩
  | .panic :: _ => ⟨true, out⟩
  | .indented text :: rest =>
    match printerIndent false out padding text with
    | none => ⟨true, out⟩
    | some next => applyWrites padding next rest
  | .literal body :: rest =>
    match out with
    | none => ⟨true, none⟩
    | some b => applyWrites padding (some ⟨b.content ++ body, false⟩) rest

/-- Go 1.27.0, src/go/doc/comment/print.go:253–275. Traverse the finite
    inline tree and execute its writes in order. The receiver's fields
    are never read. A nil DocLink still attempts the opening bracket. -/
def commentPrinterText (_receiverPresent : Bool) (out : Option IndentBuffer)
    (padding : Bytes) (text : CommentText) : CommentTextResult :=
  applyWrites padding out (commentWrites text)

private def projection (padding : Bytes) : List TextWrite → Bool × Bytes
  | [] => (false, [])
  | .panic :: _ => (true, [])
  | .indented text :: rest =>
    let (panicked, suffix) := projection padding rest
    (panicked, text.flatMap (fun b => if b = 10 then b :: padding else [b]) ++ suffix)
  | .literal text :: rest =>
    let (panicked, suffix) := projection padding rest
    (panicked, text ++ suffix)

private theorem applyWrites_spec (padding : Bytes) (out : IndentBuffer) (ws : List TextWrite)
    (h : ∀ body, TextWrite.literal body ∈ ws → body ≠ []) :
    let (panic, bytes) := projection padding ws
    applyWrites padding (some out) ws =
      ⟨panic, some ⟨out.content ++ bytes, bytes.isEmpty && out.canUnreadByte⟩⟩ := by
  induction ws generalizing out with
  | nil => simp [applyWrites, projection]
  | cons w rest ih =>
    have tail : ∀ body, TextWrite.literal body ∈ rest → body ≠ [] :=
      fun body mem => h body (List.mem_cons_of_mem _ mem)
    cases w with
    | panic => simp [applyWrites, projection]
    | literal body =>
      have nonempty := h body (List.mem_cons_self ..)
      cases body with
      | nil => contradiction
      | cons c cs =>
        simp [applyWrites, projection, ih _ tail, List.append_assoc]
    | indented body =>
      cases body with
      | nil => simp [applyWrites, printerIndent, projection, ih _ tail]
      | cons c cs =>
        simp only [applyWrites, printerIndent_spec, List.isEmpty_cons,
          Bool.false_and, projection]
        by_cases eq : c = 10 <;> simp [ih _ tail, List.append_assoc, eq]

private theorem writes_nonempty (text : CommentText) :
    ∀ body, TextWrite.literal body ∈ commentWrites text → body ≠ [] := by
  induction text with
  | empty => simp [commentWrites]
  | plain _ _ ih | italic _ _ ih | ignored _ ih => simpa [commentWrites] using ih
  | link auto _ _ ihb ihr =>
    cases auto <;> simp [commentWrites] <;> grind
  | docLink _ _ ihb ihr => simp [commentWrites]; grind
  | nilLink => simp [commentWrites]
  | nilDocLink => simp [commentWrites]

/-- Preserve the prior buffer prefix, append all output before the first
    panic, and invalidate UnreadByte exactly when new bytes were written. -/
theorem commentPrinterText_spec (present : Bool) (out : IndentBuffer)
    (padding : Bytes) (text : CommentText) :
    let (panic, bytes) := projection padding (commentWrites text)
    commentPrinterText present (some out) padding text =
      ⟨panic, some ⟨out.content ++ bytes, bytes.isEmpty && out.canUnreadByte⟩⟩ :=
  applyWrites_spec padding out _ (writes_nonempty text)

private def needsBuffer : List TextWrite → Bool
  | [] => false
  | .indented body :: rest => !body.isEmpty || needsBuffer rest
  | _ :: _ => true

private theorem applyWrites_nilBuffer (padding : Bytes) (ws : List TextWrite) :
    applyWrites padding none ws = ⟨needsBuffer ws, none⟩ := by
  induction ws with
  | nil => rfl
  | cons w rest ih =>
    cases w with
    | panic | literal => rfl
    | indented body => cases body <;> simp [applyWrites, printerIndent, needsBuffer, ih]

theorem commentPrinterText_nilBuffer (present : Bool) (padding : Bytes) (text : CommentText) :
    commentPrinterText present none padding text = ⟨needsBuffer (commentWrites text), none⟩ :=
  applyWrites_nilBuffer padding _

end GoLean.Go.Doc.Comment
