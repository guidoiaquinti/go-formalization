namespace GoLean.Text.Tabwriter

/-- Go 1.27.0, src/text/tabwriter/tabwriter.go:430–439. -/
def startEscape (previous opener : UInt8) : UInt8 :=
  if opener = 255 then 255
  else if opener = 60 then 62
  else if opener = 38 then 59
  else previous

theorem startEscape_preserves (previous opener : UInt8)
    (escape : opener ≠ 255) (tag : opener ≠ 60) (entity : opener ≠ 38) :
    startEscape previous opener = previous := by
  simp [startEscape, escape, tag, entity]

theorem startEscape_openers (previous : UInt8) :
    (startEscape previous 255, startEscape previous 60, startEscape previous 38) =
      (255, 62, 59) := rfl

end GoLean.Text.Tabwriter
