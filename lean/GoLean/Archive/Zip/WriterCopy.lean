namespace GoLean.Archive.Zip

/-- Intermediate calls are represented by their outcomes. Retention
    describes whether CreateRaw appended its copy of the header. -/
def writerCopy (openError createError copyError : Nat) (retained nonempty : Bool) :
    Nat × Bool × Bool :=
  if openError != 0 then (openError, false, false)
  else if createError != 0 then (createError, retained, false)
  else (copyError, retained, nonempty)

theorem writerCopy_openFailure (openError createError copyError : Nat)
    (retained nonempty : Bool) (h : openError ≠ 0) :
    writerCopy openError createError copyError retained nonempty = (openError, false, false) := by
  simp [writerCopy, h]

end GoLean.Archive.Zip
