namespace GoLean.Archive.Zip

/-- Observe whether the matching pooled reader is reset and wrapped. Go
    resets with no dictionary and ignores the reset error. -/
def newFlateReader (matching : Bool) (_resetFailed : Bool) : Bool × Bool :=
  if matching then (true, true) else (false, false)

/-- Observe reuse of the matching writer and the allocation level otherwise. -/
def newFlateWriter (matching : Bool) : Bool × Option Nat :=
  if matching then (true, none) else (false, some 5)

theorem newFlateReader_resetFailure : newFlateReader true true = (true, true) := rfl

theorem newFlateWriter_freshLevel : newFlateWriter false = (false, some 5) := rfl

end GoLean.Archive.Zip
