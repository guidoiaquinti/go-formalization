import GoLean.Archive.Tar.SparseMetadata

namespace GoLean.Archive.Tar

/-- Go 1.27.0 archive/tar/common.go:287–300. Valid sparse ranges have
representable endpoints and representable rounded-up starts. -/
def alignSparseEntries (entries : List SparseEntry) (size : Int) : List SparseEntry :=
  entries.filterMap fun entry =>
    let start := entry.offset + blockPadding entry.offset
    let finish := sparseEntryEndOffset entry
    let stop := if finish = size then finish else finish - blockPadding (-finish)
    if start < stop then some ⟨start, stop - start⟩ else none

private theorem roundUpBlock (offset : Int) :
    offset + blockPadding offset = (offset + 511) / 512 * 512 := by
  unfold blockPadding
  omega

private theorem roundDownBlock (offset : Int) :
    offset - blockPadding (-offset) = offset / 512 * 512 := by
  unfold blockPadding
  omega

/-- Keep each nonempty aligned interval in its original order, protecting
the exact logical file endpoint from downward rounding. -/
theorem alignSparseEntries_intervals (entries : List SparseEntry) (size : Int) :
    alignSparseEntries entries size =
      entries.filterMap (fun entry =>
        let lower := (entry.offset + 511) / 512 * 512
        let endpoint := entry.offset + entry.length
        let upper := if endpoint = size then size else endpoint / 512 * 512
        if lower < upper then some ⟨lower, upper - lower⟩ else none) := by
  unfold alignSparseEntries
  congr 1
  funext entry
  simp only [roundUpBlock, roundDownBlock, sparseEntryEndOffset]
  split <;> simp_all

end GoLean.Archive.Tar
