namespace GoLean.Archive.Tar

/-- Go 1.27.0 archive/tar/format.go:160–162. The low nine bits of
the negated offset give the distance to the next block boundary. -/
def blockPadding (offset : Int) : Int := (-offset) % 512

structure SparseEntry where
  offset : Int
  length : Int

/-- Go 1.27.0 archive/tar/common.go:216 for representable entry ends. -/
def sparseEntryEndOffset (entry : SparseEntry) : Int := entry.offset + entry.length

private def ordered (size previousEnd : Int) : List SparseEntry → Bool
  | [] => true
  | entry :: tail =>
    let endOffset := sparseEntryEndOffset entry
    decide (entry.offset ≥ 0 ∧ entry.length ≥ 0 ∧ endOffset ≤ size ∧ previousEnd ≤ entry.offset)
      && ordered size endOffset tail

/-- Go 1.27.0 archive/tar/common.go:257–278 for bounded sizes and entry offsets
whose sums cannot overflow int64. -/
def validateSparseEntries (entries : List SparseEntry) (size : Int) : Bool :=
  if size < 0 then false else ordered size 0 entries

theorem blockPadding_bounds (offset : Int) : 0 ≤ blockPadding offset ∧ blockPadding offset < 512 := by
  exact ⟨Int.emod_nonneg _ (by decide), Int.emod_lt_of_pos _ (by decide)⟩

theorem sparseEntryEndOffset_sum (entry : SparseEntry) :
    sparseEntryEndOffset entry = entry.offset + entry.length := rfl

theorem validateSparseEntries_empty (size : Int) :
    validateSparseEntries [] size = decide (size ≥ 0) := by
  by_cases negative : size < 0 <;> simp [validateSparseEntries, negative, ordered, Int.not_le.mpr, Int.le_of_not_gt]

end GoLean.Archive.Tar
