import GoLean.Archive.Zip.DataDescriptor
import Init.Data.BitVec.Basic

namespace GoLean.Archive.Zip

private def crcBit (word : BitVec 32) : BitVec 32 :=
  (word >>> 1) ^^^ (if word.getLsbD 0 then 0xedb88320 else 0)

private def crcByte (word : BitVec 32) (byte : Nat) : BitVec 32 :=
  (List.range 8).foldl (fun state _ => crcBit state) (word ^^^ BitVec.ofNat 32 byte)

private def crc32Update (initial : BitVec 32) (input : List Nat) : BitVec 32 :=
  ~~~(input.foldl crcByte (~~~initial))

structure FileWriteState where
  closed : Bool
  raw : Bool
  count : BitVec 64
  crc : BitVec 32

/-- Go 1.27.0 src/archive/zip/writer.go:631–640. Error 1 is the
    closed-file error and error 2 is the scripted writer error. -/
def fileWriterWrite (state : FileWriteState) (input : List Nat)
    (count : Nat) (failed : Bool) : Nat × Nat × FileWriteState × Nat :=
  if state.closed then (0, 1, state, 0)
  else
    let err := if failed then 2 else 0
    if state.raw then (count, err, state, 1)
    else (count, err, { state with
      count := state.count + BitVec.ofNat 64 count
      crc := crc32Update state.crc input }, 2)

structure FileCloseHeader where
  crc : Nat
  compressed : Nat
  uncompressed : Nat
  largeCompressed : Nat
  largeUncompressed : Nat
  version : Nat

structure FileCloseResult where
  closed : Bool
  header : FileCloseHeader
  error : Nat
  compressorCalls : Nat
  descriptor : Option (List Nat)

/-- Go 1.27.0 src/archive/zip/writer.go:642–670. Every live invocation
    closes the receiver before any callback. Error 1 is a repeated close,
    2 is a compressor-close error, 3 is a descriptor write error. -/
def fileWriterClose (header : FileCloseHeader) (state : FileWriteState) (descriptor closeFails descriptorFails : Bool)
    (compressedAfterClose : BitVec 64) : FileCloseResult :=
  if state.closed then ⟨true, header, 1, 0, none⟩
  else
    let emit (h : FileCloseHeader) (calls : Nat) :=
      let (packet, err) := writeDataDescriptor descriptor h.crc h.compressed h.uncompressed
        h.largeCompressed h.largeUncompressed (if descriptorFails then 3 else 0)
      ⟨true, h, err, calls, packet⟩
    if state.raw then emit header 0
    else if closeFails then ⟨true, header, 2, 1, none⟩
    else
      let compressed := compressedAfterClose.toNat
      let uncompressed := state.count.toNat
      let large := compressed > 0xffffffff || uncompressed > 0xffffffff
      emit ⟨state.crc.toNat, if large then 0xffffffff else compressed,
        if large then 0xffffffff else uncompressed, compressed, uncompressed,
        if large then 45 else header.version⟩ 1

theorem fileWriterWrite_closed (state : FileWriteState) (input : List Nat) (count : Nat) (err : Bool) :
    fileWriterWrite {state with closed := true} input count err =
      (0, 1, {state with closed := true}, 0) := rfl

theorem fileWriterClose_compressorFailure (header : FileCloseHeader) (count : BitVec 64)
    (crc : BitVec 32) (descriptor descriptorFails : Bool) (compressed : BitVec 64) :
    fileWriterClose header ⟨false, false, count, crc⟩ descriptor true descriptorFails compressed =
      ⟨true, header, 2, 1, none⟩ := rfl

end GoLean.Archive.Zip
