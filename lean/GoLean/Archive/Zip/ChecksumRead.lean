import Init.Data.BitVec.Basic
import GoLean.Archive.Zip.DataDescriptor

namespace GoLean.Archive.Zip

-- Go 1.27.0 src/archive/zip/reader.go:294–332.
-- Reports the observation after one call to a scripted backend. A digest
-- input projects the caller's CRC hash after writing the reported prefix.
structure ChecksumReceipt where
  count : Nat
  error : Nat
  position : BitVec 64
  sticky : Nat
  backendCalls : Nat
  hashWrites : Nat
  hashSums : Nat
  descriptorRead : Nat

def checksumRead (position size : BitVec 64) (sticky count backendError crc digest : Nat)
    (descriptor : Option (List Nat)) : ChecksumReceipt :=
  if sticky != 0 then ⟨0, sticky, position, sticky, 0, 0, 0, 0⟩
  else
    let position := position + BitVec.ofNat 64 count
    if position > size then ⟨0, 5, position, 0, 1, 1, 0, 0⟩
    else if backendError == 0 then ⟨count, 0, position, 0, 1, 1, 0, 0⟩
    else if backendError != 1 then ⟨count, backendError, position, backendError, 1, 1, 0, 0⟩
    else if position != size then ⟨0, 2, position, 0, 1, 1, 0, 0⟩
    else
      let compareCRC (used : Nat) :=
        let err := if crc == digest then 1 else 4
        ChecksumReceipt.mk count err position err 1 1 1 used
      match descriptor with
      | none =>
        if crc == 0 then ⟨count, 1, position, 1, 1, 1, 0, 0⟩ else compareCRC 0
      | some bytes =>
        let (used, status) := readDataDescriptor bytes crc .eof
        match status with
        | .ok => compareCRC used
        | .eof | .unexpectedEOF => ⟨count, 2, position, 2, 1, 1, 0, used⟩
        | .injected => ⟨count, 3, position, 3, 1, 1, 0, used⟩
        | .checksum => ⟨count, 4, position, 4, 1, 1, 0, used⟩

theorem checksumRead_sticky (position size : BitVec 64) (sticky count backendError crc digest : Nat)
    (descriptor : Option (List Nat)) (failed : sticky ≠ 0) :
    checksumRead position size sticky count backendError crc digest descriptor =
      ⟨0, sticky, position, sticky, 0, 0, 0, 0⟩ := by
  simp [checksumRead, failed]

theorem checksumRead_sizeMismatch (position size : BitVec 64) (count crc digest : Nat)
    (descriptor : Option (List Nat)) (short : position + BitVec.ofNat 64 count < size) :
    checksumRead position size 0 count 1 crc digest descriptor =
      ⟨0, 2, position + BitVec.ofNat 64 count, 0, 1, 1, 0, 0⟩ := by
  have unequal : position + BitVec.ofNat 64 count ≠ size := fun same => by
    rw [same] at short
    exact (BitVec.lt_irrefl size) short
  simp [checksumRead, BitVec.le_of_lt short, unequal]

end GoLean.Archive.Zip
