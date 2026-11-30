import GoLean.Runtime.PackedPageSummary

namespace GoLean.Runtime.MergeSummaries

open GoLean.Runtime.PackedPageSummary (packPallocSum unpack)

private def shift (n amount : UInt64) : UInt64 :=
  if amount < 64 then n <<< amount else 0

private def step (amount : UInt64) (state : UInt64 × UInt64 × UInt64) (i next : UInt64) :
    UInt64 × UInt64 × UInt64 :=
  let (start, most, ending) := state
  let (nextStart, nextMost, nextEnd) := unpack next
  let width := shift 1 amount
  (if start == shift i amount then start + nextStart else start,
   max (max most (ending + nextStart)) nextMost,
   if nextEnd == width then ending + width else nextEnd)

private def merge (amount index : UInt64) (state : UInt64 × UInt64 × UInt64) :
    List UInt64 → UInt64 × UInt64 × UInt64
  | [] => state
  | p :: tail => merge amount (index + 1) (step amount state index p) tail

/-- An empty input has no first packed summary and triggers a fatal bounds failure. -/
def mergeSummaries (sums : List UInt64) (amount : UInt64) : Option UInt64 :=
  match sums with
  | [] => none
  | p :: tail =>
    let (s, m, e) := merge amount 1 (unpack p) tail
    some (packPallocSum s m e)

theorem mergeSummaries_empty (amount : UInt64) : mergeSummaries [] amount = none := rfl

theorem mergeSummaries_cross :
    mergeSummaries [8796097216512, 2097153] 2 = some 6291456 := rfl

end GoLean.Runtime.MergeSummaries
