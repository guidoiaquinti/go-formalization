import GoLean.Go.Doc.Comment.HeadingDefaultID
import GoLean.Go.Doc.Comment.Unindent

namespace GoLean.Go.Doc.Comment

private abbrev Bytes := List (BitVec 8)

/-- Go 1.27.0, src/go/doc/comment/parse.go:631–633. The first byte is sliced
off before trimming. An empty line panics on the slice operation. -/
def parseHeading (_receiverPresent : Bool) (line : Bytes) : Option HeadingText :=
  match line with
  | [] => none
  | _ :: body => some (.plain (GoLean.Strings.trimSpace body) .empty)

theorem parseHeading_empty (receiver : Bool) : parseHeading receiver [] = none := rfl

theorem parseHeading_spec (receiver : Bool) (first : BitVec 8) (body : Bytes) :
    parseHeading receiver (first :: body) =
      some (.plain (GoLean.Strings.trimSpace body) .empty) := rfl

private def codeLines (lines : List Bytes) : List Bytes :=
  ((unindent lines).map Unindented.lines).getD []

/-- Go 1.27.0, src/go/doc/comment/parse.go:636–640. The returned bytes are
the Text field of a newly allocated Code block. -/
def parseCode (_receiverPresent : Bool) (lines : List Bytes) : Bytes :=
  List.intercalate [10] (codeLines lines ++ [[]])

private theorem joinWithFinal (lines : List Bytes) :
    List.intercalate [10] (lines ++ [[]]) = lines.flatMap (fun line => line ++ [10]) := by
  induction lines with
  | nil => rfl
  | cons line rest ih =>
    cases rest with
    | nil => simp [List.intercalate, List.intersperse]
    | cons next tail =>
      simp [List.intercalate, List.intersperse] at ih ⊢
      exact ih

theorem parseCode_spec (receiver : Bool) (lines : List Bytes) :
    parseCode receiver lines =
      (((unindent lines).map Unindented.lines).getD []).flatMap (fun line => line ++ [10]) := by
  exact joinWithFinal (codeLines lines)

end GoLean.Go.Doc.Comment
