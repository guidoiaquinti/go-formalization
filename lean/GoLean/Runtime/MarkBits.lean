namespace GoLean.Runtime.MarkBits

-- Go 1.27.0, runtime/mbitmap.go:1238–1261,1295–1303.
def isMarked (byte mask : UInt8) : Bool := byte &&& mask != 0

def setMarked (byte mask : UInt8) : UInt8 := byte ||| mask

def setMarkedNonAtomic (byte mask : UInt8) : UInt8 := byte ||| mask

def clearMarked (byte mask : UInt8) : UInt8 := byte &&& ~~~mask

structure Cursor where
  offset : UInt64
  mask : UInt8
  index : UInt64

def advance (c : Cursor) : Cursor :=
  if c.mask == 128 then
    ⟨c.offset + 1, 1, c.index + 1⟩
  else
    ⟨c.offset, c.mask <<< 1, c.index + 1⟩

theorem isMarked_disjoint : isMarked 0x55 0xAA = false := rfl
theorem setMarked_preserves_neighbors : setMarked 0x81 0x06 = 0x87 := rfl
theorem setMarkedNonAtomic_agrees (byte mask : UInt8) :
    setMarkedNonAtomic byte mask = setMarked byte mask := rfl
theorem clearMarked_preserves_neighbors : clearMarked 0x87 0x06 = 0x81 := rfl

theorem advance_boundary (offset index : UInt64) :
    advance ⟨offset, 128, index⟩ = ⟨offset + 1, 1, index + 1⟩ := rfl

theorem advance_same_byte (offset index : UInt64) (mask : UInt8) (h : mask ≠ 128) :
    advance ⟨offset, mask, index⟩ = ⟨offset, mask <<< 1, index + 1⟩ := by
  simp [advance, h]

end GoLean.Runtime.MarkBits
