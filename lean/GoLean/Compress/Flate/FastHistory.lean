import GoLean.Compress.Flate.MatchLength

namespace GoLean.Compress.Flate.FastHistory

def maxOffset : Nat := 32768
def blockSize : Nat := 65535
def allocation : Nat := 5 * blockSize
def resetThreshold : Int := 2147483648 - allocation - blockSize - 1

structure History where
  bytes : Array (BitVec 8) := #[]
  capacity : Nat := 0
  current : Int := 0

private def shift (n : Int) : Int := (BitVec.ofInt 32 n).toInt

/-- Go 1.27.0 compress/flate/deflatefast.go:58. The tag identifies the
selected concrete encoder. An absent result represents the panic. -/
def newFastEnc (level : Int) : Option (Nat × History) :=
  if 1 ≤ level ∧ level ≤ 6 then some (level.toNat,{ current := blockSize }) else none

/-- Go 1.27.0 compress/flate/deflatefast.go:86. In the modeled domain,
the appended block fits after allocation or compaction. -/
def addBlock (history : History) (src : Array (BitVec 8)) : Option (Nat × History) := do
  let h ←
    if history.bytes.size + src.size ≤ history.capacity then some history
    else if history.capacity == 0 then some { history with capacity := allocation }
    else if history.capacity < 2 * maxOffset || history.bytes.size < maxOffset then none
    else
      let dropped := history.bytes.size - maxOffset
      some { history with bytes := history.bytes.extract dropped history.bytes.size,
                          current := shift (history.current + dropped) }
  return (h.bytes.size,{ h with bytes := h.bytes ++ src })

/-- Go 1.27.0 compress/flate/deflatefast.go:110. Offsets index one visible source. -/
def matchLenLimited (s t : Nat) (src : List (BitVec 8)) : Option Nat :=
  if t ≤ src.length ∧ s ≤ src.length then
    matchLen ((src.drop s).take 254) (src.length-t) (src.drop t)
  else none

/-- Go 1.27.0 compress/flate/deflatefast.go:118. The visible suffix sets the left bound. -/
def matchLenLong (s t : Nat) (src : List (BitVec 8)) : Option Nat :=
  if t ≤ src.length ∧ s ≤ src.length then matchLen (src.drop s) (src.length-t) (src.drop t)
  else none

/-- Go 1.27.0 compress/flate/deflatefast.go:123. Allocation can clear the
old visible length before the offset advances. -/
def reset (h : History) : History :=
  let oldLength := if h.capacity < allocation then 0 else h.bytes.size
  let current :=
    if h.current ≤ resetThreshold then shift (h.current + maxOffset + oldLength) else h.current
  ⟨#[],max h.capacity allocation,current⟩

/-- Go 1.27.0 compress/flate/deflatefast.go:135. The abstract handle denotes
the original object and carries no copied state. -/
def getFastGen (handle : Option Nat) : Option Nat := handle

theorem newFastEnc_zero : newFastEnc 0 = none := rfl

theorem addBlock_empty :
    (addBlock {} #[32]).map (fun (i,h) => (i,h.capacity,h.bytes)) = some (0,allocation,#[32]) :=
  rfl

theorem matchLenLimited_emptySuffix (src : List (BitVec 8)) :
    matchLenLimited src.length src.length src = some 0 := by
  simp [matchLenLimited, matchLen_empty]

theorem matchLenLong_emptySuffix (src : List (BitVec 8)) :
    matchLenLong src.length src.length src = some 0 := by
  simp [matchLenLong, matchLen_empty]

theorem reset_atThreshold : (reset { current := resetThreshold }).current = 2147123205 := rfl

theorem getFastGen_receiver (handle : Option Nat) : getFastGen handle = handle := rfl

end GoLean.Compress.Flate.FastHistory
