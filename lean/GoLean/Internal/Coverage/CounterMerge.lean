namespace GoLean.Internal.Coverage.CounterMerge

/-- Go 1.27.0 internal/coverage/cmerge/merge.go:73–83. -/
def saturatingAdd (dst src : BitVec 32) : BitVec 32 × Bool :=
  let sum := dst.toNat + src.toNat
  let truncated := BitVec.ofNat 32 sum
  if truncated.toNat != sum then (0xffffffff,true) else (truncated,false)

def mergerSaturatingAdd (pending : Bool) (dst src : BitVec 32) : BitVec 32 × Bool :=
  let (value, overflow) := saturatingAdd dst src
  (value,pending || overflow)

private def mergePair (setMode : Bool) (pending : Bool) (dst src : BitVec 32) :
    BitVec 32 × Bool :=
  if setMode then (if src == 0 then dst else 1,pending)
  else mergerSaturatingAdd pending dst src

private def mergeLoop (setMode : Bool) (pending : Bool) :
    List (BitVec 32) → List (BitVec 32) → List (BitVec 32) × Bool
  | dst :: dsts, src :: srcs =>
    let (value,overflow) := mergePair setMode pending dst src
    let (values,overflow) := mergeLoop setMode overflow dsts srcs
    (value :: values,overflow)
  | _, _ => ([],pending)

/-- A length mismatch preserves dst and the pending overflow. Success
returns the accumulated overflow and clears it. -/
def mergeCounters (setMode pending : Bool) (dst src : List (BitVec 32)) :
    List (BitVec 32) × Bool × Bool × Bool :=
  if dst.length != src.length then (dst,true,false,pending)
  else
    let (values,overflow) := mergeLoop setMode pending dst src
    (values,false,overflow,false)

theorem saturatingAdd_value (dst src : BitVec 32) :
    (saturatingAdd dst src).1.toNat = min (2^32-1) (dst.toNat+src.toNat) := by
  let sum := dst.toNat + src.toNat
  have reduced : (BitVec.ofNat 32 sum).toNat = sum % 2^32 := BitVec.toNat_ofNat _ _
  change (if (BitVec.ofNat 32 sum).toNat != sum then ((0xffffffff : BitVec 32), true)
    else (BitVec.ofNat 32 sum, false)).1.toNat = min (2^32-1) sum
  by_cases fits : sum < 2^32
  · have limit : sum ≤ 2^32-1 := by omega
    simp [reduced, Nat.mod_eq_of_lt fits, Nat.min_eq_right limit]
  · have limit : 2^32-1 ≤ sum := by omega
    have modulus : sum % 2^32 < 2^32 := Nat.mod_lt _ (by decide)
    have different : sum % 2^32 ≠ sum := by omega
    simp [reduced, different, Nat.min_eq_left limit]

theorem mergerSaturatingAdd_pending (dst src : BitVec 32) :
    (mergerSaturatingAdd true dst src).2 = true := by
  simp [mergerSaturatingAdd]

theorem mergeCounters_length_error (setMode pending : Bool) (dst src : List (BitVec 32))
    (different : dst.length ≠ src.length) :
    mergeCounters setMode pending dst src = (dst,true,false,pending) := by
  simp [mergeCounters, different]

theorem mergeCounters_empty (setMode pending : Bool) :
    mergeCounters setMode pending [] [] = ([],false,pending,false) := rfl

end GoLean.Internal.Coverage.CounterMerge
