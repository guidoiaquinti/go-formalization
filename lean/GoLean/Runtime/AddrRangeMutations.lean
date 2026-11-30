import GoLean.Runtime.AddressRange

namespace GoLean.Runtime.AddrRangeMutations

open GoLean.Runtime.AddressRange (OffAddr Range lessThan lessEqual)

def subtract (offset : UInt64) (a b : Range) : Option Range :=
  if lessEqual offset b.base a.base && lessEqual offset a.limit b.limit then
    some ⟨⟨0⟩, ⟨0⟩⟩
  else if lessThan offset a.base b.base && lessThan offset b.limit a.limit then
    none
  else if lessThan offset b.limit a.limit && lessThan offset a.base b.limit then
    some {a with base := b.limit}
  else if lessThan offset a.base b.base && lessThan offset b.base a.limit then
    some {a with limit := b.base}
  else some a

private def alignDown (value alignment : UInt64) : UInt64 :=
  value &&& ~~~(alignment - 1)

private def alignUp (value alignment : UInt64) : UInt64 :=
  alignDown (value + alignment - 1) alignment

def takeFromFront (a : Range) (length alignment : UInt64) : Range × UInt64 × Bool :=
  let next := alignUp a.base.word alignment + length
  if next > a.limit.word then (a, 0, false)
  else ({a with base := ⟨next⟩}, next - length, true)

def takeFromBack (a : Range) (length alignment : UInt64) : Range × UInt64 × Bool :=
  let next := alignDown (a.limit.word - length) alignment
  if a.base.word > next then (a, 0, false)
  else ({a with limit := ⟨next⟩}, next, true)

/-- The input range endpoints are in the same segment; intermediate cuts remain there. -/
def removeGreaterEqual (offset : UInt64) (a : Range) (cut : OffAddr) : Range :=
  if lessEqual offset cut a.base then ⟨⟨0⟩, ⟨0⟩⟩
  else if lessEqual offset a.limit cut then a
  else {a with limit := cut}

theorem subtract_interior :
    subtract 0 ⟨⟨1⟩, ⟨9⟩⟩ ⟨⟨2⟩, ⟨8⟩⟩ = none := rfl
theorem takeFromFront_align :
    (takeFromFront ⟨⟨3⟩, ⟨18⟩⟩ 4 8).2 = (8, true) := rfl
theorem takeFromBack_align :
    (takeFromBack ⟨⟨3⟩, ⟨18⟩⟩ 4 8).2 = (8, true) := rfl
theorem removeGreaterEqual_interior :
    (removeGreaterEqual 0 ⟨⟨3⟩, ⟨18⟩⟩ ⟨8⟩).limit.word = 8 := rfl

end GoLean.Runtime.AddrRangeMutations
