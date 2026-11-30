import GoLean.Encoding.Binary.EndianRead
import GoLean.Encoding.Binary.EndianPut

namespace GoLean.Archive.Zip

open GoLean.Encoding.Binary

abbrev BufferByte := BitVec 8

/-- A nonnil slice carries all bytes up to capacity and its visible length.
    none represents a nil slice held by a nonnil buffer pointer. -/
abbrev Buffer := Option (List BufferByte × Nat)

def visibleBytes (b : Buffer) : List BufferByte :=
  (b.map fun (storage, size) => storage.take size).getD []

def advanceBuffer (b : Buffer) (n : Nat) : Buffer :=
  b.map fun (storage, size) => (storage.drop n, size - n)

private def readValue (b : Buffer) (width : Nat) (operation : List BufferByte → Option Nat) :
    Option (Nat × Buffer) :=
  (operation (visibleBytes b)).map fun value => (value, advanceBuffer b width)

/-- Go 1.27.0 src/archive/zip/reader.go:693–715. A missing result denotes a
    bounds panic before pointer or backing state changes. -/
def readBufUint8 (b : Buffer) : Option (Nat × Buffer) :=
  readValue b 1 (fun bytes => bytes.head?.map BitVec.toNat)
def readBufUint16 (b : Buffer) : Option (Nat × Buffer) := readValue b 2 littleUint16
def readBufUint32 (b : Buffer) : Option (Nat × Buffer) := readValue b 4 littleUint32
def readBufUint64 (b : Buffer) : Option (Nat × Buffer) := readValue b 8 littleUint64

/-- Go 1.27.0 src/archive/zip/reader.go:717–721. The prefix can be formed
    up to capacity, but advancing still requires n at most the visible length. -/
def readBufSub (b : Buffer) (n : Int) : Option (Buffer × Buffer) :=
  let size := (b.map Prod.snd).getD 0
  if n < 0 || size < n.toNat then none
  else some (b.map (fun (storage, _) => (storage, n.toNat)), advanceBuffer b n.toNat)

private def writeValue (b : Buffer) (width word : Nat) :
    Option (Buffer × Buffer) :=
  let (ok, encoded) := putWord false width word (visibleBytes b)
  if !ok then none else
    let updated := b.map fun (storage, size) => (encoded ++ storage.drop size, size)
    some (updated, advanceBuffer updated width)

/-- Go 1.27.0 src/archive/zip/writer.go:722–741. The write first checks
    visible length, updates the backing slice and advances only on success. -/
def writeBufUint8 (b : Buffer) (word : BitVec 8) := writeValue b 1 word.toNat
def writeBufUint16 (b : Buffer) (word : BitVec 16) := writeValue b 2 word.toNat
def writeBufUint32 (b : Buffer) (word : BitVec 32) := writeValue b 4 word.toNat
def writeBufUint64 (b : Buffer) (word : BitVec 64) := writeValue b 8 word.toNat

theorem readBufUint8_empty (storage : List BufferByte) : readBufUint8 (some (storage, 0)) = none := rfl

theorem readBufUint16_order :
    readBufUint16 (some ([1, 2, 3], 3)) = some (513, some ([3], 1)) := rfl
theorem readBufUint32_order :
    readBufUint32 (some ([1, 2, 3, 4, 5], 5)) = some (67305985, some ([5], 1)) := rfl
theorem readBufUint64_order :
    readBufUint64 (some ([1, 2, 3, 4, 5, 6, 7, 8], 8)) = some (578437695752307201, some ([], 0)) := rfl

theorem readBufSub_zero (storage : List BufferByte) (size : Nat) :
    readBufSub (some (storage, size)) 0 = some (some (storage, 0), some (storage, size)) := by
  simp [readBufSub, advanceBuffer]

theorem writeBufUint8_order :
    writeBufUint8 (some ([2, 3], 1)) 1 = some (some ([1, 3], 1), some ([3], 0)) := rfl
theorem writeBufUint16_order :
    writeBufUint16 (some ([0, 0, 3], 2)) 513 = some (some ([1, 2, 3], 2), some ([3], 0)) := rfl
theorem writeBufUint32_order :
    writeBufUint32 (some ([0, 0, 0, 0, 5], 4)) 67305985 =
      some (some ([1, 2, 3, 4, 5], 4), some ([5], 0)) := rfl
theorem writeBufUint64_order :
    writeBufUint64 (some ([0, 0, 0, 0, 0, 0, 0, 0], 8)) 578437695752307201 =
      some (some ([1, 2, 3, 4, 5, 6, 7, 8], 8), some ([], 0)) := rfl

end GoLean.Archive.Zip
