namespace GoLean.Go.Token

/-- Go 1.27.0 src/go/token/position.go:149–157. A nil or empty
table has no previous offset. -/
def fileAddLine (size offset : Int) (lines : Option (List Int)) : Option (List Int) :=
  let old := lines.getD []
  if old.getLast?.all (· < offset) && offset < size then some (old ++ [offset]) else lines

private def validOffsets (size : Int) : Option Int → List Int → Bool
  | _, [] => true
  | prev, offset :: rest =>
    prev.all (· < offset) && offset < size && validOffsets size (some offset) rest

/-- Go 1.27.0 src/go/token/position.go:192–213. Keep the previous
table on failed validation and copy the slice descriptor on success. -/
def fileSetLines (size : Int) (old proposed : Option (List Int)) : Bool × Option (List Int) :=
  if validOffsets size none (proposed.getD []) then (true, proposed) else (false, old)

theorem fileAddLine_rejectSize (size offset : Int) (lines : Option (List Int)) (outside : size ≤ offset) :
    fileAddLine size offset lines = lines := by
  simp [fileAddLine, Int.not_lt.mpr outside]

theorem fileSetLines_empty (size : Int) (old : Option (List Int)) :
    fileSetLines size old (some []) = (true, some []) := rfl

theorem fileSetLines_rejectSize (size offset : Int) (old : Option (List Int)) (outside : size ≤ offset) :
    fileSetLines size old (some [offset]) = (false, old) := by
  simp [fileSetLines, validOffsets, Int.not_lt.mpr outside]

theorem fileAddLine_accept (size offset : Int) (lines : Option (List Int))
    (ordered : (lines.getD []).getLast?.all (· < offset) = true) (within : offset < size) :
    fileAddLine size offset lines = some (lines.getD [] ++ [offset]) := by
  simp [fileAddLine, ordered, within]

theorem fileAddLine_rejectPrevious (size offset : Int) (lines : Option (List Int))
    (unordered : (lines.getD []).getLast?.all (· < offset) = false) :
    fileAddLine size offset lines = lines := by
  simp [fileAddLine, unordered]

theorem fileSetLines_sortedExample :
    fileSetLines 12 none (some [0, 4, 8]) = (true, some [0, 4, 8]) := rfl

theorem fileSetLines_duplicateExample :
    fileSetLines 12 (some [0, 4, 8]) (some [0, 0]) = (false, some [0, 4, 8]) := rfl

end GoLean.Go.Token
