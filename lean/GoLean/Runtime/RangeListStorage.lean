import GoLean.Runtime.AddressRange

namespace GoLean.Runtime.RangeListStorage

open GoLean.Runtime.AddressRange (Range OffAddr size lessThan)

structure Storage where
  ranges : List Range
  capacity : Nat
  total : UInt64

def init : Storage := ⟨[], 16, 0⟩

def cloneInto (source : Storage) (destinationCapacity : Nat) : Storage × Bool :=
  let reuse := source.ranges.length <= destinationCapacity
  ({ source with capacity := if reuse then destinationCapacity else source.capacity }, reuse)

private def merge (before suffix : List Range) (incoming : Range) : List Range × Bool :=
  let low := before.getLast?
  let high := suffix.head?
  let down := low.any (fun r => r.limit.word == incoming.base.word)
  let up := high.any (fun r => incoming.limit.word == r.base.word)
  let begin := if down then (low.map (·.base)).getD incoming.base else incoming.base
  let stop := if up then (high.map (·.limit)).getD incoming.limit else incoming.limit
  ((if down then before.dropLast else before) ++ [⟨begin, stop⟩] ++
    (if up then suffix.drop 1 else suffix), down || up)

/-- The incoming positive range does not intersect the already sorted ranges. -/
def add (offset : UInt64) (state : Storage) (incoming : Range) : Option Storage :=
  let width := size offset incoming
  if width == 0 then none else
    let before := state.ranges.takeWhile (fun r => lessThan offset r.base incoming.base)
    let (ranges, reused) := merge before (state.ranges.drop before.length) incoming
    let capacity :=
      if reused || state.ranges.length < state.capacity then state.capacity else state.capacity * 2
    some ⟨ranges, capacity, state.total + width⟩

theorem init_capacity : init.capacity = 16 := rfl
theorem cloneInto_reuse (s : Storage) (n : Nat) (h : s.ranges.length <= n) :
    cloneInto s n = ({s with capacity := n}, true) := by simp [cloneInto, h]
theorem add_empty (offset : UInt64) (s : Storage) (base : OffAddr) :
    add offset s ⟨base, base⟩ = none := by
  simp [add, size, GoLean.Runtime.AddressRange.lessThan]
theorem add_bridge :
    (add 0 ⟨[⟨⟨1⟩,⟨3⟩⟩, ⟨⟨5⟩,⟨7⟩⟩], 2, 4⟩ ⟨⟨3⟩,⟨5⟩⟩).map (·.total) =
      some 6 := rfl

end GoLean.Runtime.RangeListStorage
