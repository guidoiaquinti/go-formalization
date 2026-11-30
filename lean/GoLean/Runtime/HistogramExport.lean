namespace GoLean.Runtime.HistogramExport

abbrev Counter := BitVec 64

structure Value where
  histogramKind : Bool
  previous : Option (Option (List Counter))
  scalar : Counter

structure Initialization where
  histogramReused : Bool
  countsReused : Bool
  scalar : Counter
  bucketLength : Nat
  counts : Option (List Counter)
  panic : Bool

/-- runtime/metrics.go:955 stores the histogram and new bucket slice before
    testing count length. Passing zero buckets consequently panics after
    those updates, preserving the count slice in a reused histogram. -/
def float64HistOrInit (v : Value) (bucketLength : Nat) : Initialization :=
  let reused := v.histogramKind && v.previous.isSome
  let old := if reused then v.previous.join else none
  let oldLength := (old.getD []).length
  if bucketLength == 0 then
    ⟨reused, oldLength > 0, v.scalar, 0, old, true⟩
  else
    let length := bucketLength - 1
    if oldLength == length then
      ⟨reused, oldLength > 0, v.scalar, bucketLength, old, false⟩
    else
      ⟨reused, false, v.scalar, bucketLength, some (List.replicate length 0), false⟩

/-- runtime/histogram.go:138–148. Start with the histogram layout, then load
    underflow, each regular count and overflow in their export order. -/
def write (v : Value) (under : Counter) (counts : List Counter) (over : Counter) : Initialization :=
  let hist := float64HistOrInit v (counts.length + 3)
  {hist with counts := some (under :: (counts ++ [over]))}

theorem float64HistOrInit_preserves_count_storage (counts : List Counter) (scalar : Counter) :
    (float64HistOrInit ⟨true, some (some counts), scalar⟩ (counts.length + 1)).counts = some counts := by
  simp [float64HistOrInit]

theorem float64HistOrInit_empty_buckets (v : Value) :
    (float64HistOrInit v 0).panic = true := by rfl

theorem write_order (v : Value) (under : Counter)
    (counts : List Counter) (over : Counter) :
    (write v under counts over).counts = some (under :: (counts ++ [over])) := rfl

end GoLean.Runtime.HistogramExport
