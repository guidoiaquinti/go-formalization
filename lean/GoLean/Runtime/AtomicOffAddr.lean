namespace GoLean.Runtime.AtomicOffAddr

private def signBit : UInt64 := 0x8000000000000000
private def marked (x : UInt64) : Bool := x >= signBit

private def signedLT (x y : UInt64) : Bool :=
  (x ^^^ signBit) < (y ^^^ signBit)

/-- Sequential effect of the CAS loop with no competing writer. -/
def clear (old : UInt64) : UInt64 :=
  if marked old then old else 0

def storeMin (offset old address : UInt64) : UInt64 :=
  let new := address - offset
  if signedLT old new then old else new

def storeUnmark (offset old markedAddress newAddress : UInt64) : UInt64 :=
  if old == 0 - (markedAddress - offset) then newAddress - offset else old

def storeMarked (offset address : UInt64) : UInt64 :=
  0 - (address - offset)

def load (offset old : UInt64) : UInt64 × Bool :=
  if marked old then (0 - old + offset, true) else (old + offset, false)

theorem clear_mark : clear 0xffffffffffffffff = 0xffffffffffffffff := rfl
theorem storeMin_mark : storeMin 4 0xffffffffffffffff 5 = 0xffffffffffffffff := rfl
theorem storeUnmark_match : storeUnmark 4 0xffffffffffffffff 5 7 = 3 := rfl
theorem storeMarked_zero (offset : UInt64) : storeMarked offset offset = 0 := by
  simp [storeMarked]
theorem load_signed_min : load 1 0x8000000000000000 = (0x8000000000000001, true) := rfl

end GoLean.Runtime.AtomicOffAddr
