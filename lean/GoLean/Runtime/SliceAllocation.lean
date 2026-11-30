namespace GoLean.Runtime.SliceAllocation

inductive Failure where
  | length | capacity
  deriving DecidableEq

def panicmakeslicelen : Failure := .length

def panicmakeslicecap : Failure := .capacity

theorem panicmakeslicelen_distinct : panicmakeslicelen ≠ .capacity := by decide

theorem panicmakeslicecap_distinct : panicmakeslicecap ≠ .length := by decide

private def exceedsMaxAlloc (width : Nat) (length : Int) : Bool :=
  length < 0 || width * length.toNat > 2 ^ 48

/-- Go 1.27.0 runtime/slice.go:102–118 in the 48-bit heap profile. -/
def makeslice (width : Nat) (length capacity : Int) : Except Failure Nat :=
  if exceedsMaxAlloc width capacity || length < 0 || length > capacity then
    if exceedsMaxAlloc width length then .error panicmakeslicelen
    else .error panicmakeslicecap
  else .ok (width * capacity.toNat)

theorem makeslice_negativeLength (width : Nat) (length capacity : Int) (negative : length < 0) :
    makeslice width length capacity = .error .length := by
  simp [makeslice, exceedsMaxAlloc, panicmakeslicelen, negative]

/-- Go 1.27.0 runtime/slice.go:120–131. Int conversion preserves int64 here. -/
def makeslice64 (width : Nat) (length capacity : Int) : Except Failure Nat :=
  makeslice width length capacity

theorem makeslice64_delegates (width : Nat) (length capacity : Int) :
    makeslice64 width length capacity = makeslice width length capacity := rfl

/-- Go 1.27.0 runtime/slice.go:39–87, supported source and allocation sizes. -/
def makeslicecopy (width : Nat) (length : Int) (source : List Nat) :
    Except Failure (List Nat) :=
  if exceedsMaxAlloc width length then .error panicmakeslicelen
  else if width == 0 then .ok []
  else .ok (source.take length.toNat ++ List.replicate (length.toNat - source.length) 0)

theorem makeslicecopy_truncates (width : Nat) (length : Int) (source : List Nat)
    (valid : exceedsMaxAlloc width length = false) (nonzero : width ≠ 0)
    (short : length.toNat ≤ source.length) :
    makeslicecopy width length source = .ok (source.take length.toNat) := by
  simp [makeslicecopy, valid, nonzero, Nat.sub_eq_zero_of_le short]

/-- Go 1.27.0 runtime/slice.go:392–427. Snapshot the source for memmove overlap. -/
def slicecopy (width toLength fromLength fromOffset toOffset : Nat) (storage : List Nat) :
    Nat × List Nat :=
  let n := min toLength fromLength
  let count := width * n
  if count == 0 then (n, storage)
  else
    let snapshot := (storage.drop fromOffset).take count
    (n, storage.take toOffset ++ snapshot ++ storage.drop (toOffset + count))

theorem slicecopy_zeroWidth (dst src fromOffset toOffset : Nat) (storage : List Nat) :
    slicecopy 0 dst src fromOffset toOffset storage = (min dst src, storage) := by
  simp [slicecopy]

end GoLean.Runtime.SliceAllocation
