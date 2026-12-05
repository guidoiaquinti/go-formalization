import GoLean.Compress.Bzip2.BitReader

namespace GoLean.Compress.Bzip2

/-- Go 1.27.0, src/compress/bzip2/bzip2.go:19–21. -/
def structuralError (detail : List Nat) : List Nat :=
  ("bzip2 data invalid: ".toUTF8.data.toList.map UInt8.toNat) ++ detail

structure HeaderState where
  bits : BitReader
  fileCRC : Nat := 0
  blockSize : Nat := 0
  tableSize : Nat := 0

/-- Go 1.27.0, src/compress/bzip2/bzip2.go:46–50. -/
def newReader (input : List Nat) (direct : Bool) : HeaderState :=
  { bits := newBitReader input direct }

/-- Go 1.27.0, src/compress/bzip2/bzip2.go:57–83.
The optional string denotes a StructuralError detail; the bit reader retains
a separate EOF state, which the caller can prioritize. -/
def readerSetup (state : HeaderState) (needMagic : Bool) : Option String × HeaderState :=
  let (magic, bits) := if needMagic then bitReaderReadBits64 state.bits 16 else (0, state.bits)
  if needMagic && magic != 0x425a then
    (some "bad magic value", {state with bits})
  else
    let (encoding, bits) := bitReaderReadBits64 bits 8
    if encoding != 104 then
      (some "non-Huffman entropy encoding", {state with bits})
    else
      let (level, bits) := bitReaderReadBits64 bits 8
      if level.toNat < 49 || level.toNat > 57 then
        (some "invalid compression level", {state with bits})
      else
        let size := 100000 * (level.toNat - 48)
        (none, { bits, fileCRC := 0, blockSize := size, tableSize := max state.tableSize size })

theorem structuralError_preserves_detail (detail : List Nat) :
    (structuralError detail).drop 20 = detail := by
  have prefixSize : ("bzip2 data invalid: ".toUTF8.data.toList.map UInt8.toNat).length = 20 := by decide
  rw [← prefixSize]
  exact List.drop_append_length

theorem newReader_pending (input : List Nat) (direct : Bool) :
    (newReader input direct).bits.pending = 0 ∧ (newReader input direct).tableSize = 0 := by
  exact ⟨rfl, rfl⟩

theorem readerSetup_levelOne (state : HeaderState) (afterEncoding afterLevel : BitReader)
    (encoding : bitReaderReadBits64 state.bits 8 = (104, afterEncoding))
    (level : bitReaderReadBits64 afterEncoding 8 = (49, afterLevel)) :
    (readerSetup state false).2.blockSize = 100000 := by
  simp [readerSetup, encoding, level]

end GoLean.Compress.Bzip2
