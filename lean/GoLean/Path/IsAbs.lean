namespace GoLean.Path

/-- Go 1.27.0, src/path/path.go:212. The empty guard precedes indexing. -/
def isAbs (path : List UInt8) : Bool :=
  if path.isEmpty then false else path[0]! == 47

theorem isAbs_iff (path : List UInt8) :
    isAbs path = true ↔ ∃ tail, path = 47 :: tail := by
  cases path with
  | nil => simp [isAbs]
  | cons first tail =>
    simp [isAbs, beq_iff_eq]

end GoLean.Path
