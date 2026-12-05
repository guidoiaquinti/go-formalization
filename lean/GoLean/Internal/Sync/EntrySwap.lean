namespace GoLean.Internal.Sync

/-- Go 1.27.0 internal/sync/hashtriemap.go:603–626.
Models the observable contents and order of the overflow chain. -/
def entrySwap [BEq κ] (key : κ) (value : υ) :
    List (κ × υ) → Option υ × List (κ × υ)
  | [] => (none, [])
  | (stored, previous) :: rest =>
    if stored == key then (some previous, (key, value) :: rest)
    else
      let (old, updated) := entrySwap key value rest
      (old, (stored, previous) :: updated)

theorem entrySwap_match [BEq κ] [LawfulBEq κ] (key : κ) (old new : υ)
    (tail : List (κ × υ)) :
    entrySwap key new ((key, old) :: tail) = (some old, (key, new) :: tail) := by
  simp [entrySwap]

theorem entrySwap_skip [BEq κ] (key other : κ) (previous new : υ)
    (tail : List (κ × υ)) (h : (other == key) = false) :
    entrySwap key new ((other, previous) :: tail) =
      ((entrySwap key new tail).1, (other, previous) :: (entrySwap key new tail).2) := by
  simp [entrySwap, h]

/-- Go 1.27.0 internal/sync/hashtriemap.go:632–653. -/
def entryCompareAndSwap [BEq κ] (key : κ) (old new : υ) (equal : υ → υ → Bool) :
    List (κ × υ) → Bool × List (κ × υ)
  | [] => (false, [])
  | (stored, value) :: rest =>
    if stored == key && equal value old then (true, (key, new) :: rest)
    else
      let (swapped, updated) := entryCompareAndSwap key old new equal rest
      (swapped, (stored, value) :: updated)

theorem entryCompareAndSwap_match [BEq κ] [LawfulBEq κ] (key : κ) (value old new : υ)
    (equal : υ → υ → Bool) (tail : List (κ × υ)) (h : equal value old = true) :
    entryCompareAndSwap key old new equal ((key, value) :: tail) =
      (true, (key, new) :: tail) := by
  simp [entryCompareAndSwap, h]

theorem entryCompareAndSwap_rejected [BEq κ] (key : κ) (value old new : υ)
    (equal : υ → υ → Bool) (h : equal value old = false) :
    entryCompareAndSwap key old new equal [(key, value)] = (false, [(key, value)]) := by
  simp [entryCompareAndSwap, h]

/-- Go 1.27.0 internal/sync/hashtriemap.go:660–677. -/
def entryLoadAndDelete [BEq κ] (key : κ) : List (κ × υ) → Option υ × List (κ × υ)
  | [] => (none, [])
  | (stored, value) :: rest =>
    if stored == key then (some value, rest)
    else
      let (removed, updated) := entryLoadAndDelete key rest
      (removed, (stored, value) :: updated)

theorem entryLoadAndDelete_head [BEq κ] [LawfulBEq κ] (key : κ) (value : υ)
    (tail : List (κ × υ)) :
    entryLoadAndDelete key ((key, value) :: tail) = (some value, tail) := by
  simp [entryLoadAndDelete]

theorem entryLoadAndDelete_skip [BEq κ] (key other : κ) (value : υ)
    (tail : List (κ × υ)) (h : (other == key) = false) :
    entryLoadAndDelete key ((other, value) :: tail) =
      ((entryLoadAndDelete key tail).1, (other, value) :: (entryLoadAndDelete key tail).2) := by
  simp [entryLoadAndDelete, h]

/-- Go 1.27.0 internal/sync/hashtriemap.go:682–698. -/
def entryCompareAndDelete [BEq κ] (key : κ) (old : υ) (equal : υ → υ → Bool) :
    List (κ × υ) → Bool × List (κ × υ)
  | [] => (false, [])
  | (stored, value) :: rest =>
    if stored == key && equal value old then (true, rest)
    else
      let (removed, updated) := entryCompareAndDelete key old equal rest
      (removed, (stored, value) :: updated)

theorem entryCompareAndDelete_head [BEq κ] [LawfulBEq κ] (key : κ) (value old : υ)
    (equal : υ → υ → Bool) (tail : List (κ × υ)) (h : equal value old = true) :
    entryCompareAndDelete key old equal ((key, value) :: tail) = (true, tail) := by
  simp [entryCompareAndDelete, h]

theorem entryCompareAndDelete_rejected [BEq κ] (key : κ) (value old : υ)
    (equal : υ → υ → Bool) (h : equal value old = false) :
    entryCompareAndDelete key old equal [(key, value)] = (false, [(key, value)]) := by
  simp [entryCompareAndDelete, h]

end GoLean.Internal.Sync
