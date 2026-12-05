import GoLean.Go.Types.ErrorViews

namespace GoLean.Go.Token

structure Position where
  filename : String
  offset : Int
  line : Int
  column : Int

/-- Go 1.27.0 src/go/token/position.go:33–34. The outer option
represents a nil receiver, which panics on field access. -/
def positionIsValid (pos : Option Position) : Option Bool :=
  pos.map fun p => decide (0 < p.line)

theorem positionIsValid_iff (p : Position) :
    positionIsValid (some p) = some true ↔ 0 < p.line := by
  simp [positionIsValid]

theorem positionIsValid_nil : positionIsValid none = none := rfl

/-- Go 1.27.0 src/go/token/position.go:36–59. Offset is not printed.
The same formatter is used by the go/types error view. -/
def positionString (p : Position) : String :=
  GoLean.Go.Types.ErrorViews.positionString ⟨p.filename, p.line, p.column⟩

theorem positionString_offset (p : Position) (offset : Int) :
    positionString {p with offset := offset} = positionString p := rfl

theorem positionString_noLocation (offset line column : Int) (invalid : line ≤ 0) :
    positionString ⟨"", offset, line, column⟩ = "-" := by
  simp [positionString, GoLean.Go.Types.ErrorViews.positionString, Int.not_lt.mpr invalid]

/-- Go 1.27.0 src/go/token/position.go:85–94. NoPos is zero. -/
def posIsValid (pos : Int) : Bool := pos != 0

theorem posIsValid_iff (pos : Int) : posIsValid pos = true ↔ pos ≠ 0 := by
  simp [posIsValid]

end GoLean.Go.Token
