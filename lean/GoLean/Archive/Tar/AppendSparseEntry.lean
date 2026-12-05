import GoLean.Archive.Tar.SparseMetadata

namespace GoLean.Archive.Tar

inductive SparseAppendError where
  | tooLong

private def maxSparseEntries : Nat := 2 ^ 20

/-- Go 1.27.0 archive/tar/reader.go:643–648. Allocation and slice views
are represented by the resulting entry sequence. -/
def appendSparseEntry (entries : List SparseEntry) (entry : SparseEntry) :
    Except SparseAppendError (List SparseEntry) :=
  if entries.length ≥ maxSparseEntries then .error .tooLong
  else .ok (entries ++ [entry])

theorem appendSparseEntry_below (entries : List SparseEntry) (entry : SparseEntry)
    (below : entries.length < 1048576) :
    appendSparseEntry entries entry = .ok (entries ++ [entry]) := by
  simp [appendSparseEntry, maxSparseEntries, Nat.not_le.mpr below]

theorem appendSparseEntry_atOrAbove (entries : List SparseEntry) (entry : SparseEntry)
    (full : 1048576 ≤ entries.length) :
    appendSparseEntry entries entry = .error .tooLong := by
  simp [appendSparseEntry, maxSparseEntries, full]

end GoLean.Archive.Tar
