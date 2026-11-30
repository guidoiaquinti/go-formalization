namespace GoLean.Runtime.GCBitAddress

-- Go 1.27.0 src/runtime/mheap.go:2859–2867 and mbitmap.go:1088–1108,1174–1201.
def bytep (base n : UInt64) : UInt64 :=
  base + n

structure BitPointer where
  address : UInt64
  mask : UInt8
  deriving DecidableEq, Repr

def bitp (base n : UInt64) : BitPointer :=
  ⟨bytep base (n / 8), 1 <<< (n % 8).toNat.toUInt8⟩

def allocBitsForIndex (base index : UInt64) : BitPointer × UInt64 :=
  (bitp base index, index)

def refillAllocCache (bytes : Nat → UInt8) (whichByte : UInt16) : UInt64 :=
  let offset := whichByte.toNat
  let byte (i : Nat) : UInt64 := (bytes (offset + i)).toNat.toUInt64
  ~~~(byte 0 ||| (byte 1 <<< 8) ||| (byte 2 <<< 16) ||| (byte 3 <<< 24) |||
       (byte 4 <<< 32) ||| (byte 5 <<< 40) ||| (byte 6 <<< 48) ||| (byte 7 <<< 56))

def isFree (bytes : Nat → UInt8) (freeIndex : UInt16) (index : UInt64) : Bool :=
  if index < freeIndex.toUInt64 then false
  else
    let p := bitp 0 index
    bytes p.address.toNat &&& p.mask == 0

def isFreeOrNewlyAllocated (bytes : Nat → UInt8) (freeIndexForScan : UInt16) (index : UInt64) : Bool :=
  isFree bytes freeIndexForScan index

theorem bytep_wraps : bytep 0xffffffffffffffff 1 = 0 := rfl
theorem bitp_boundary : bitp 100 7 = ⟨100, 128⟩ ∧ bitp 100 8 = ⟨101, 1⟩ :=
  ⟨rfl, rfl⟩
theorem allocBitsForIndex_preserves_index (base index : UInt64) :
    (allocBitsForIndex base index).2 = index := rfl
theorem refillAllocCache_order :
    refillAllocCache (fun i => if i == 1 then 1 else if i == 8 then 0x80 else 0) 1 =
      0x7ffffffffffffffe := rfl
theorem isFree_before_threshold (bytes : Nat → UInt8) (first : UInt16) (index : UInt64)
    (h : index < first.toUInt64) : isFree bytes first index = false := by
  simp [isFree, h]
theorem isFreeOrNewlyAllocated_at_scan_threshold :
    isFreeOrNewlyAllocated (fun i => if i == 1 then 2 else 0) 8 8 = true := rfl

end GoLean.Runtime.GCBitAddress
