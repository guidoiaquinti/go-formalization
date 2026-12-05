import GoLean.Strings.TrimSpace

namespace GoLean.Go.Doc.Comment

/-- Go 1.27.0, src/go/doc/comment/parse.go:623. The trim operation
is delegated to the byte-level model of strings.TrimSpace. -/
def isHeading (line : List (BitVec 8)) : Bool :=
  if line.length < 2 then false
  else line.headD 0 == 35 &&
       (line[1]?.getD 0 == 32 || line[1]?.getD 0 == 9) &&
       GoLean.Strings.trimSpace line != [35]

theorem isHeading_spec (line : List (BitVec 8)) :
    isHeading line = true ↔
      ∃ separator rest, line = 35 :: separator :: rest ∧
        (separator = 32 ∨ separator = 9) ∧
        GoLean.Strings.trimSpace line ≠ [35] := by
  cases line with
  | nil => simp [isHeading]
  | cons first tail =>
    cases tail with
    | nil => simp [isHeading]
    | cons separator rest =>
      simp [isHeading, and_assoc]

end GoLean.Go.Doc.Comment
