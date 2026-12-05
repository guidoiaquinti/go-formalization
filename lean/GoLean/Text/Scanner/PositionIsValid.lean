namespace GoLean.Text.Scanner

/-- Go 1.27.0, text/scanner/scanner.go:27–36.
The optional line projects the only field read from the receiver.
An absent line represents a nil receiver and the result then denotes a panic. -/
def positionIsValid : Option Int → Option Bool
  | none => none
  | some line => some (decide (0 < line))

theorem positionIsValid_true_iff_positive (line : Int) :
    positionIsValid (some line) = some true ↔ line ≥ 1 := by
  simp [positionIsValid]
  omega

theorem positionIsValid_nil : positionIsValid none = none := rfl

end GoLean.Text.Scanner
