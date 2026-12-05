namespace GoLean.Go.Doc.Comment

private abbrev Bytes := List UInt8

structure IndentBuffer where
  content : Bytes
  canUnreadByte : Bool

private def indentWrites (padding : Bytes) : Bytes → Bytes
  | [] => []
  | b :: rest =>
    if b == 10 then 10 :: (padding ++ indentWrites padding rest)
    else b :: indentWrites padding rest

/-- Go 1.27.0, src/go/doc/comment/print.go:278–288. Coalesces writes
from each Cut iteration in their original order. Receiver fields are
never read. An absent buffer with nonempty input panics. -/
def printerIndent (_receiverPresent : Bool) (out : Option IndentBuffer)
    (padding text : Bytes) : Option (Option IndentBuffer) :=
  if text.isEmpty then some out
  else out.map fun b => some ⟨b.content ++ indentWrites padding text, false⟩

private theorem indentWrites_spec (padding text : Bytes) :
    indentWrites padding text = text.flatMap (fun b => if b = 10 then b :: padding else [b]) := by
  induction text with
  | nil => rfl
  | cons b bs ih =>
    by_cases h : b = 10 <;> simp [indentWrites, ih, h]

theorem printerIndent_spec (present : Bool) (out : IndentBuffer) (padding text : Bytes) :
    printerIndent present (some out) padding text =
      some (some ⟨out.content ++ text.flatMap (fun b => if b = 10 then b :: padding else [b]),
        text.isEmpty && out.canUnreadByte⟩) := by
  cases text <;> simp [printerIndent, indentWrites_spec]

theorem printerIndent_nilBuffer (present : Bool) (padding text : Bytes) :
    printerIndent present none padding text = if text.isEmpty then some none else none := by
  simp [printerIndent]

end GoLean.Go.Doc.Comment
