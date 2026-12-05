import GoLean.Archive.Tar.SparseMetadata

namespace GoLean.Archive.Tar

private def invertSparseFrom (size previousEnd : Int) : List SparseEntry → List SparseEntry
  | [] => [⟨previousEnd, size - previousEnd⟩]
  | item :: rest =>
    if item.length = 0 then invertSparseFrom size previousEnd rest
    else
      let tail := invertSparseFrom size (sparseEntryEndOffset item) rest
      if previousEnd < item.offset then ⟨previousEnd, item.offset - previousEnd⟩ :: tail
      else tail

/-- Go 1.27.0 archive/tar/common.go:310–326. The final complementary
interval is emitted even when it is empty. -/
def invertSparseEntries (entries : List SparseEntry) (size : Int) : List SparseEntry :=
  invertSparseFrom size 0 entries

private def sparseComplement (entries : List SparseEntry) (size start : Int) : List SparseEntry :=
  let occupied := entries.filter fun item => item.length != 0
  let starts := start :: occupied.map (fun item => item.offset + item.length)
  let ends := occupied.map SparseEntry.offset
  let intervals := List.zipWith (fun a b => (⟨a, b - a⟩ : SparseEntry)) starts ends
  let last := starts.getLastD start
  intervals.filter (fun item => item.length > 0) ++ [⟨last, size - last⟩]

private theorem invertSparseFrom_complement (entries : List SparseEntry) (size start : Int) :
    invertSparseFrom size start entries = sparseComplement entries size start := by
  induction entries generalizing start with
  | nil => simp [invertSparseFrom, sparseComplement]
  | cons item rest ih =>
    by_cases empty : item.length = 0
    · simp [invertSparseFrom, sparseComplement, empty, ih]
    ·
      simp [invertSparseFrom, sparseComplement, empty, ih, sparseEntryEndOffset,
        List.getLastD_cons, -List.getLastD_eq_getLast?]
      cases rest.filter (fun item => item.length != 0) <;>
        by_cases gap : start < item.offset <;> simp [List.filter_cons, gap]

/-- Complement the nonempty occupied intervals. The pairing exposes each
positive gap, followed by the remaining extent through the logical size. -/
theorem invertSparseEntries_complement (entries : List SparseEntry) (size : Int) :
    invertSparseEntries entries size = sparseComplement entries size 0 :=
  invertSparseFrom_complement entries size 0

end GoLean.Archive.Tar
