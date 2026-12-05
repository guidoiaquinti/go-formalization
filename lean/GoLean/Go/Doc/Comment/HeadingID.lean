import GoLean.Go.Doc.Comment.HeadingDefaultID

namespace GoLean.Go.Doc.Comment

structure HeadingIDResult where
  calls : List (Option HeadingText)
  result : Option (List Nat)

/-- Go 1.27.0, src/go/doc/comment/print.go:65–70. The outer option denotes
a printer pointer. The inner option denotes the HeadingID field. A missing
result represents a panic and retains the call that preceded it. -/
def headingID (printer : Option (Option (Option HeadingText → Option (List Nat))))
    (heading : Option HeadingText) : HeadingIDResult :=
  match printer with
  | none => ⟨[], none⟩
  | some none => ⟨[], heading.map headingDefaultID⟩
  | some (some callback) => ⟨[heading], callback heading⟩

theorem headingID_nilPrinter (heading : Option HeadingText) :
    headingID none heading = ⟨[], none⟩ := rfl

theorem headingID_default (heading : Option HeadingText) :
    headingID (some none) heading =
      ⟨[], match heading with
        | none => none
        | some text => some (headingDefaultID text)⟩ := by
  cases heading <;> rfl

theorem headingID_callback (callback : Option HeadingText → Option (List Nat))
    (heading : Option HeadingText) :
    headingID (some (some callback)) heading = ⟨[heading], callback heading⟩ := rfl

end GoLean.Go.Doc.Comment
