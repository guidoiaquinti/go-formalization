namespace GoLean.Go.Doc

/-- Go 1.27.0, src/go/doc/reader.go:244–253. The initial text is absent
for a nil receiver. The delegated CommentGroup.Text produces raw bytes or
panics. A nonempty old document causes one separator even when the new
text is empty. -/
def readDoc (old : Option (List Nat)) (commentText : Except Unit (List Nat)) :
    Except Unit (List Nat) :=
  match commentText with
  | .error () => .error ()
  | .ok text =>
    match old with
    | none => .error ()
    | some bytes => .ok (if bytes.isEmpty then text else bytes ++ [10] ++ text)

theorem readDoc_spec (old : List Nat) (text : List Nat) :
    readDoc (some old) (.ok text) = .ok (old ++ (if old = [] then [] else [10]) ++ text) := by
  cases old <;> rfl

theorem readDoc_nilReceiver (text : Except Unit (List Nat)) :
    readDoc none text = .error () := by
  cases text <;> rfl

theorem readDoc_commentFailure (old : Option (List Nat)) :
    readDoc old (.error ()) = .error () := rfl

end GoLean.Go.Doc
