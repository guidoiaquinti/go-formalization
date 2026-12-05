namespace GoLean.Go.Doc.Comment

/-- Models the heading-level field of a non-nil printer.
    Go 1.27.0: src/go/doc/comment/print.go, lines 58–63.
    No arithmetic or conversion occurs in the Go method, so the model
    can use mathematical integers for every representable Go int. -/
def headingLevel (level : Int) : Int :=
  if level ≤ 0 then 3 else level

theorem headingLevel_of_nonpositive (level : Int) (h : level ≤ 0) :
    headingLevel level = 3 := by
  simp [headingLevel, h]

theorem headingLevel_of_positive (level : Int) (h : 0 < level) :
    headingLevel level = level := by
  simp [headingLevel, Int.not_le.mpr h]

end GoLean.Go.Doc.Comment
