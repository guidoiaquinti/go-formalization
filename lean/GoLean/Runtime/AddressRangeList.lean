import GoLean.Runtime.AddressRange
import GoLean.Runtime.AddrRangeMutations

namespace GoLean.Runtime.AddressRangeList

open GoLean.Runtime.AddressRange (Range OffAddr lessEqual lessThan size)

def findSucc (offset addr : UInt64) (ranges : List Range) : Nat :=
  (ranges.takeWhile (fun r => lessEqual offset r.base ⟨addr⟩)).length

def contains (offset addr : UInt64) (ranges : List Range) : Bool :=
  let pivot := findSucc offset addr ranges
  if pivot == 0 then false
  else (ranges[pivot - 1]?.map fun r =>
    GoLean.Runtime.AddressRange.contains offset r addr).getD false

def findAddrGreaterEqual (offset addr : UInt64) (ranges : List Range) : Option (UInt64 × Bool) :=
  let pivot := findSucc offset addr ranges
  if pivot == 0 then ranges.head?.map (fun r => (r.base.word, true))
  else if contains offset addr ranges then some (addr, true)
  else some ((ranges[pivot]?.map fun r => (r.base.word, true)).getD (0, false))

def totalBytes (offset : UInt64) (ranges : List Range) : UInt64 :=
  ranges.foldl (fun total r => total + size offset r) 0

def removeLast (offset bytes : UInt64) (ranges : List Range) : Range × List Range :=
  match ranges.getLast? with
  | none => (⟨⟨0⟩, ⟨0⟩⟩, [])
  | some r =>
    if size offset r > bytes then
      let next : OffAddr := ⟨r.limit.word - bytes⟩
      (⟨next, r.limit⟩, ranges.dropLast ++ [⟨r.base, next⟩])
    else (r, ranges.dropLast)

def removeGreaterEqual (offset addr : UInt64) (ranges : List Range) : List Range :=
  (ranges.takeWhile (fun r => lessThan offset r.base ⟨addr⟩)).map fun r =>
    GoLean.Runtime.AddrRangeMutations.removeGreaterEqual offset r ⟨addr⟩

theorem findSucc_empty (offset word : UInt64) : findSucc offset word [] = 0 := rfl
theorem contains_limit : contains 0 3 [⟨⟨1⟩, ⟨3⟩⟩] = false := rfl
theorem findAddrGreaterEqual_empty (offset word : UInt64) :
    findAddrGreaterEqual offset word [] = none := rfl
theorem removeLast_suffix : removeLast 0 2 [⟨⟨2⟩, ⟨6⟩⟩] =
    (⟨⟨4⟩, ⟨6⟩⟩, [⟨⟨2⟩, ⟨4⟩⟩]) := rfl
theorem removeGreaterEqual_same_base :
    removeGreaterEqual 0 1 [⟨⟨1⟩, ⟨3⟩⟩] = [] := rfl

end GoLean.Runtime.AddressRangeList
