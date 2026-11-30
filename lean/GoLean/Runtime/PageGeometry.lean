namespace GoLean.Runtime.PageGeometry

private def pageBytes : UInt64 := 8192
private def chunkBytes : UInt64 := 4194304
private def arenaBytes : UInt64 := 67108864
private def chunkL2Bits : UInt64 := 13

/-- The replay uses the 48-bit Unix heap geometry with the runtime arena offset. -/
def chunkIndex (offset address : UInt64) : UInt64 := (address - offset) / chunkBytes
def chunkBase (offset idx : UInt64) : UInt64 := idx * chunkBytes + offset
def chunkPageIndex (address : UInt64) : UInt64 := address % chunkBytes / pageBytes
def chunkL1 (idx : UInt64) : UInt64 := idx >>> chunkL2Bits
def chunkL2 (idx : UInt64) : UInt64 := idx &&& ((1 <<< chunkL2Bits) - 1)

def arenaIndex (offset address : UInt64) : UInt64 := (address - offset) / arenaBytes
def arenaBase (offset idx : UInt64) : UInt64 := idx * arenaBytes + offset
def arenaL1 (_ : UInt64) : UInt64 := 0
def arenaL2 (idx : UInt64) : UInt64 := idx

theorem chunkIndex_next : chunkIndex 0 4194304 = 1 := rfl
theorem chunkBase_first : chunkBase 0 1 = 4194304 := rfl
theorem chunkPageIndex_last : chunkPageIndex 4194303 = 511 := rfl
theorem chunkL1_boundary : chunkL1 8192 = 1 := rfl
theorem chunkL2_boundary : chunkL2 8192 = 0 := rfl
theorem arenaIndex_next : arenaIndex 0 67108864 = 1 := rfl
theorem arenaBase_first : arenaBase 0 1 = 67108864 := rfl
theorem arenaL1_zero (idx : UInt64) : arenaL1 idx = 0 := rfl
theorem arenaL2_identity (idx : UInt64) : arenaL2 idx = idx := rfl

end GoLean.Runtime.PageGeometry
