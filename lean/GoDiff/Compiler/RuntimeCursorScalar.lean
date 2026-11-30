import GoLean.Compiler.RuntimeCursorScalar
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.RuntimeCursorScalar

def main : IO Unit := runTuple fun row => do
  let operation :: endian :: pointerBytes :: value :: offset :: size :: raw := row |
    throw (IO.userError "expected scalar write and initial symbol data")
  let bytes ← raw.mapM (wordInput 8)
  let data : Data := ⟨bytes, size.toNat⟩
  let offset := offset.toNat
  let bigEndian := endian != 0
  let result ← match operation with
    | 0 => pure (writeBool (value != 0) offset data)
    | 1 => pure (writeUint8 value.toNat offset data)
    | 2 => pure (writeUint16 bigEndian value.toNat offset data)
    | 3 => pure (writeUint32 bigEndian value.toNat offset data)
    | 4 => pure (writeInt32 bigEndian value offset data)
    | 5 => pure (writeInt bigEndian pointerBytes.toNat value offset data)
    | 6 => pure (writeUintptr bigEndian pointerBytes.toNat value.toNat offset data)
    | _ => throw (IO.userError "unknown scalar operation")
  let hex := "0123456789abcdef".toList.toArray
  let out := result.bytes.flatMap fun b => [hex[b.toNat / 16]!, hex[b.toNat % 16]!]
  return s!"{result.size}:{String.ofList out}"
