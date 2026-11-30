namespace GoLean.Runtime.SummaryIndex

private def levelValue (values : List UInt64) (level : Int) : Option UInt64 :=
  if level < 0 then none else values[level.toNat]?

private def shift (level : Int) : Option UInt64 :=
  levelValue [34, 31, 28, 25, 22] level

private def bits (level : Int) : Option UInt64 :=
  levelValue [14, 3, 3, 3, 3] level

/-- Arithmetic on the 48-bit heap profile. Invalid levels return none. -/
def offAddrToLevelIndex (offset : UInt64) (level : Int) (address : UInt64) : Option UInt64 :=
  (shift level).map ((address - offset) >>> ·)

def levelIndexToOffAddr (offset : UInt64) (level : Int) (index : UInt64) : Option UInt64 :=
  (shift level).map fun n => (index <<< n) + offset

def addrsToSummaryRange (offset : UInt64) (level : Int) (base limit : UInt64) : Option (UInt64 × UInt64) :=
  (shift level).map fun n => ((base - offset) >>> n, ((limit - 1 - offset) >>> n) + 1)

def blockAlignSummaryRange (level : Int) (lo hi : UInt64) : Option (UInt64 × UInt64) :=
  (bits level).map fun n =>
    let mask : UInt64 := ((1 : UInt64) <<< n) - 1
    (lo &&& ~~~mask, (hi + mask) &&& ~~~mask)

def maxSearchAddr (offset : UInt64) : UInt64 := offset + 281474976710655

theorem offAddrToLevelIndex_leaf : offAddrToLevelIndex 0 4 4194304 = some 1 := rfl
theorem levelIndexToOffAddr_root : levelIndexToOffAddr 0 0 1 = some 17179869184 := rfl
theorem addrsToSummaryRange_edge :
    addrsToSummaryRange 0 4 0 4194304 = some (0, 1) := rfl
theorem blockAlignSummaryRange_leaf :
    blockAlignSummaryRange 4 7 9 = some (0, 16) := rfl
theorem maxSearchAddr_max : maxSearchAddr 0 + 1 = 281474976710656 := rfl

end GoLean.Runtime.SummaryIndex
